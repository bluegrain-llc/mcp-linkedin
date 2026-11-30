package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, e := NewStore(filepath.Join(t.TempDir(), "private"))
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func savedStore(t *testing.T) *Store {
	t.Helper()
	s := testStore(t)
	if e := s.Save("personal", testSession(t), false); e != nil {
		t.Fatal(e)
	}
	return s
}
func TestUA02PrivateDeviceSurvivesRestartAndFailedAttempts(t *testing.T) {
	s := testStore(t)
	first, e := s.AndroidDevice("personal", nil)
	if e != nil {
		t.Fatal(e)
	}
	secondStore, e := NewStore(s.Root)
	if e != nil {
		t.Fatal(e)
	}
	second, e := secondStore.AndroidDevice("personal", nil)
	if e != nil {
		t.Fatal(e)
	}
	if first != second {
		t.Fatal("installation changed on restart")
	}
	credentials, _ := NewCredentials("synthetic@example.invalid", "synthetic-password")
	_, e = s.Login(context.Background(), "personal", credentials, false, nil, roundTrip(func(*http.Request) (*http.Response, error) { return response(403, "{}"), nil }))
	requireError(t, e)
	after, e := s.AndroidDevice("personal", nil)
	if e != nil || first != after {
		t.Fatal("denial rotated installation")
	}
	for _, name := range []string{"../outside", "a/b", "", "a b"} {
		_, e = s.Load(name)
		requireError(t, e)
	}
	info, e := os.Stat(s.Root)
	if e != nil || info.Mode().Perm() != 0700 {
		t.Fatal("root permissions incorrect")
	}
	p, _ := s.path("devices", "personal")
	info, e = os.Stat(p)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("device permissions incorrect")
	}
}
func TestPrivateStorageRejectsSymlinksLooseFilesAndMalformedSession(t *testing.T) {
	s := savedStore(t)
	p, _ := s.path("accounts", "personal")
	outside := filepath.Join(t.TempDir(), "outside")
	os.WriteFile(outside, []byte(`{"private":"DO_NOT_TOUCH"}`), 0600)
	os.Remove(p)
	if e := os.Symlink(outside, p); e != nil {
		t.Fatal(e)
	}
	_, e := s.Load("personal")
	requireError(t, e)
	e = s.Save("personal", testSession(t), true)
	requireError(t, e)
	data, _ := os.ReadFile(outside)
	if string(data) != `{"private":"DO_NOT_TOUCH"}` {
		t.Fatal("symlink target changed")
	}
	os.Remove(p)
	os.WriteFile(p, []byte(`{}`), 0644)
	_, e = s.Load("personal")
	requireError(t, e)
	os.Chmod(p, 0600)
	os.WriteFile(p, []byte(`{"schema":1,"authentication":"android"}`), 0600)
	_, e = s.Load("personal")
	requireError(t, e)
	os.Remove(p)
	os.Remove(filepath.Dir(p))
	os.Symlink(t.TempDir(), filepath.Dir(p))
	_, e = s.Load("personal")
	requireError(t, e)
}
func TestAUTH01NativePOSTAndAUTH02IndependentMeBeforeSave(t *testing.T) {
	s := testStore(t)
	credentials, _ := NewCredentials("  synthetic@example.invalid  ", "  Exact+password&\n")
	calls := 0
	var installation string
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		exists, e := s.Exists("personal")
		if e != nil || exists {
			t.Fatal("session saved before independent identity verification")
		}
		switch calls {
		case 1:
			contract := spec(t)["requests"].(map[string]any)["native_login"].(map[string]any)
			if r.Method != contract["method"] || r.URL.Path != contract["path"] {
				t.Fatalf("unexpected bootstrap or authentication request: %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("User-Agent") != "ANDROID OS" {
				t.Fatal("auth UA wrong")
			}
			if e = r.ParseForm(); e != nil {
				t.Fatal(e)
			}
			if r.Form.Get("session_key") != "synthetic@example.invalid" || r.Form.Get("session_password") != "  Exact+password&\n" || r.Form.Get("rememberMeOptIn") != "false" || r.Form.Get("JSESSIONID") != r.Header.Get("Csrf-Token") {
				t.Fatal("native form does not preserve credential or CSRF fields")
			}
			installation = r.Header.Get("X-UDID")
			result := response(200, `{"login_result":"PASS"}`)
			result.Header.Add("Set-Cookie", `li_at=synthetic-rotated; Domain=.linkedin.com; Path=/; Secure; HttpOnly`)
			result.Header.Add("Set-Cookie", `JSESSIONID="ajax:1111111111111111111"; Domain=.linkedin.com; Path=/; Secure`)
			result.Header.Add("Set-Cookie", `foreign=SHOULD_NOT_PERSIST; Domain=example.com; Path=/; Secure`)
			return result, nil
		case 2:
			if r.Method != "GET" || r.URL.Path != "/voyager/api/me" || r.Header.Get("User-Agent") == "ANDROID OS" || r.Header.Get("X-UDID") != installation {
				t.Fatal("independent me request does not use API device headers")
			}
			if r.Header.Get("Csrf-Token") != "ajax:1111111111111111111" {
				t.Fatal("rotated CSRF lost")
			}
			cookie, e := r.Cookie("li_at")
			if e != nil || cookie.Value != "synthetic-rotated" {
				t.Fatal("rotated session lost")
			}
			return response(200, meJSON), nil
		default:
			t.Fatal("unexpected retry")
			return nil, nil
		}
	})
	result, e := s.Login(context.Background(), "personal", credentials, false, nil, transport)
	if e != nil {
		t.Fatal(e)
	}
	if result["connected"] != true || calls != 2 {
		t.Fatal("native login did not finish verification")
	}
	session, e := s.Load("personal")
	if e != nil {
		t.Fatal(e)
	}
	if session.Cookies["li_at"] != "synthetic-rotated" || session.Device.InstallationID != installation {
		t.Fatal("verified state not retained")
	}
	if _, ok := session.Cookies["foreign"]; ok {
		t.Fatal("foreign cookie persisted")
	}
	p, _ := s.path("accounts", "personal")
	info, _ := os.Stat(p)
	if info.Mode().Perm() != 0600 {
		t.Fatal("session file not private")
	}
}
func TestAUTH03FailedReplacementPreservesPreviousSession(t *testing.T) {
	for _, mode := range []string{"denied", "missing-cookies", "unrecognized-me", "challenge", "auth-size"} {
		t.Run(mode, func(t *testing.T) {
			s := savedStore(t)
			before, _ := s.Load("personal")
			p, _ := s.path("accounts", "personal")
			oldData, _ := os.ReadFile(p)
			credentials, _ := NewCredentials("synthetic@example.invalid", "SYNTHETIC_PRIVATE_PASSWORD")
			calls := 0
			transport := roundTrip(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 {
					if mode == "denied" {
						return response(403, `{"error":"SYNTHETIC_PRIVATE_PASSWORD"}`), nil
					}
					if mode == "challenge" {
						return response(200, `{"challenge_url":"SYNTHETIC_PRIVATE_PASSWORD"}`), nil
					}
					if mode == "auth-size" {
						return response(200, `{"x":"`+strings.Repeat("x", 1_000_000)+`"}`), nil
					}
					result := response(200, `{"login_result":"PASS"}`)
					if mode != "missing-cookies" {
						result.Header.Add("Set-Cookie", `li_at=synthetic-other; Path=/; Secure`)
					}
					return result, nil
				}
				return response(200, `{"notMemberIdentity":true}`), nil
			})
			_, e := s.Login(context.Background(), "personal", credentials, true, nil, transport)
			requireError(t, e)
			if strings.Contains(e.Error(), "SYNTHETIC_PRIVATE_PASSWORD") {
				t.Fatal("secret leaked")
			}
			afterData, _ := os.ReadFile(p)
			if string(oldData) != string(afterData) {
				t.Fatal("failed reconnect changed previous session")
			}
			after, _ := s.Load("personal")
			if before.Fingerprint() != after.Fingerprint() {
				t.Fatal("previous session changed")
			}
		})
	}
}
func TestAUTH04StagedCredentialsExpireConsumeOnceAndStayPrivate(t *testing.T) {
	s := testStore(t)
	credentials, _ := NewCredentials("synthetic@example.invalid", "SYNTHETIC_TEST_SECRET")
	if e := s.Stage("personal", credentials); e != nil {
		t.Fatal(e)
	}
	p, _ := s.path("pending-login", "personal")
	info, _ := os.Stat(p)
	if info.Mode().Perm() != 0600 {
		t.Fatal("staging permissions incorrect")
	}
	var wg sync.WaitGroup
	var successes atomic.Int32
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, e := s.ConsumeStaged("personal")
			if e == nil {
				if c.password != "SYNTHETIC_TEST_SECRET" {
					t.Error("secret changed")
				}
				successes.Add(1)
			} else if strings.Contains(e.Error(), "SYNTHETIC_TEST_SECRET") {
				t.Error("secret leaked")
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatal("staged credentials consumed more or less than once", successes.Load())
	}
	for _, created := range []float64{float64(time.Now().Unix() - 901), float64(time.Now().Unix() + 60), 0} {
		if e := writePrivate(p, Object{"username": "synthetic", "password": "SYNTHETIC_TEST_SECRET", "created_at": created}); e != nil {
			t.Fatal(e)
		}
		_, e := s.ConsumeStaged("personal")
		requireError(t, e)
		if _, e = os.Stat(p); !errors.Is(e, os.ErrNotExist) {
			t.Fatal("invalid staged attempt was not consumed")
		}
	}
	if e := s.Stage("personal", credentials); e != nil {
		t.Fatal(e)
	}
	_, e := s.ConnectStaged(context.Background(), "personal", false, roundTrip(func(*http.Request) (*http.Response, error) {
		if _, e := os.Stat(p); !errors.Is(e, os.ErrNotExist) {
			t.Error("password not removed before network dispatch")
		}
		return nil, errors.New("synthetic network failure")
	}))
	requireError(t, e)
	_, e = s.ConsumeStaged("personal")
	requireError(t, e)
}
func TestStagedSymlinkIsConsumedWithoutReadingTarget(t *testing.T) {
	s := testStore(t)
	p, _ := s.path("pending-login", "personal")
	outside := filepath.Join(t.TempDir(), "secret")
	os.WriteFile(outside, []byte(`PRIVATE_TARGET`), 0600)
	os.Symlink(outside, p)
	_, e := s.ConsumeStaged("personal")
	requireError(t, e)
	data, _ := os.ReadFile(outside)
	if string(data) != "PRIVATE_TARGET" {
		t.Fatal("symlink target was modified")
	}
}

func TestWRITE01AtMostOnceConcurrentAndRestart(t *testing.T) {
	s := savedStore(t)
	var sends atomic.Int32
	transport := roundTrip(func(*http.Request) (*http.Response, error) {
		sends.Add(1)
		time.Sleep(10 * time.Millisecond)
		return response(200, `{"value":{"entityUrn":"urn:li:msg_message:ACK"}}`), nil
	})
	a := &Actions{Store: s, Transport: transport}
	prepared, e := a.PrepareMessengerMessage("personal", "urn:li:fsd_profile:TEST", "urn:li:msg_conversation:TEST", "  Exact text\n")
	if e != nil {
		t.Fatal(e)
	}
	id := prepared["action_id"].(string)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			otherStore, _ := NewStore(s.Root)
			other := &Actions{Store: otherStore, Transport: transport}
			_, _ = other.Execute(context.Background(), "personal", id)
		}()
	}
	wg.Wait()
	if sends.Load() != 1 {
		t.Fatal("message dispatched more than once", sends.Load())
	}
	restartedStore, _ := NewStore(s.Root)
	restarted := &Actions{Store: restartedStore, Transport: transport}
	result, e := restarted.Execute(context.Background(), "personal", id)
	if e != nil {
		t.Fatal(e)
	}
	if sends.Load() != 1 || result["state"] != "succeeded" || result["text"] != "  Exact text\n" {
		t.Fatal("successful replay changed dispatch or exact text")
	}
}
func TestWRITE01DispatchClaimSurvivesUncertainFailure(t *testing.T) {
	s := savedStore(t)
	calls := 0
	a := &Actions{Store: s}
	a.Transport = roundTrip(func(*http.Request) (*http.Response, error) { calls++; return nil, io.ErrUnexpectedEOF })
	prepared, e := a.PrepareMessage("personal", "123", "hello")
	if e != nil {
		t.Fatal(e)
	}
	id := prepared["action_id"].(string)
	_, e = a.Execute(context.Background(), "personal", id)
	requireError(t, e)
	status, e := a.Status("personal", id)
	if e != nil || status["state"] != "dispatched" {
		t.Fatal("uncertain dispatch was not retained")
	}
	restartStore, _ := NewStore(s.Root)
	restart := &Actions{Store: restartStore, Transport: a.Transport}
	_, e = restart.Execute(context.Background(), "personal", id)
	requireError(t, e)
	if calls != 1 {
		t.Fatal("uncertain write retried")
	}
}
func TestWRITE02ExpirySessionBindingAndAccountOwnership(t *testing.T) {
	for _, mode := range []string{"expired", "future", "changed-session", "wrong-account", "bad-ack"} {
		t.Run(mode, func(t *testing.T) {
			s := savedStore(t)
			calls := 0
			a := &Actions{Store: s, Transport: roundTrip(func(*http.Request) (*http.Response, error) { calls++; return response(200, `{}`), nil })}
			prepared, e := a.PrepareMessage("personal", "123", "hello")
			if e != nil {
				t.Fatal(e)
			}
			id := prepared["action_id"].(string)
			switch mode {
			case "expired", "future":
				record, _ := a.load("personal", id)
				record.Created = time.Now().Unix() - 901
				if mode == "future" {
					record.Created = time.Now().Unix() + 60
				}
				p, _ := a.path(id)
				if e = writePrivate(p, record); e != nil {
					t.Fatal(e)
				}
			case "changed-session":
				session, _ := s.Load("personal")
				session.Cookies["li_at"] = "synthetic-other"
				if e = s.Save("personal", session, true); e != nil {
					t.Fatal(e)
				}
			case "wrong-account":
				_, e = a.Execute(context.Background(), "different", id)
				requireError(t, e)
				if calls != 0 {
					t.Fatal("wrong-account action reached network")
				}
				return
			}
			_, e = a.Execute(context.Background(), "personal", id)
			requireError(t, e)
			if mode == "bad-ack" {
				if calls != 1 {
					t.Fatal("expected single dispatch")
				}
				_, e = a.Execute(context.Background(), "personal", id)
				requireError(t, e)
				if calls != 1 {
					t.Fatal("unrecognized acknowledgement retried")
				}
			} else if calls != 0 {
				t.Fatal("invalid action reached network")
			}
		})
	}
}
func TestSessionCorruptionHasSafeErrors(t *testing.T) {
	s := testStore(t)
	p, _ := s.path("accounts", "personal")
	if e := writePrivate(p, Object{"schema": 1, "authentication": "android", "cookies": Object{"li_at": "SYNTHETIC_PRIVATE"}}); e != nil {
		t.Fatal(e)
	}
	_, e := s.Load("personal")
	requireError(t, e)
	encoded, _ := json.Marshal(e.Error())
	if strings.Contains(string(encoded), "SYNTHETIC_PRIVATE") {
		t.Fatal("secret leaked")
	}
}
