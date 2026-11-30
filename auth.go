package linkedin

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Credentials struct{ username, password string }

func (c Credentials) String() string { return "Credentials{redacted}" }
func NewCredentials(username, password string) (Credentials, error) {
	if strings.TrimSpace(username) == "" || len(username) > 512 || password == "" || len(password) > 4096 {
		return Credentials{}, errors.New("enter a valid username and password locally")
	}
	return Credentials{strings.TrimSpace(username), password}, nil
}
func (s *Store) Stage(account string, credentials Credentials) error {
	if _, e := NewCredentials(credentials.username, credentials.password); e != nil {
		return e
	}
	p, e := s.path("pending-login", account)
	if e != nil {
		return e
	}
	return writePrivate(p, Object{"username": credentials.username, "password": credentials.password, "created_at": time.Now().Unix()})
}
func (s *Store) ConsumeStaged(account string) (Credentials, error) {
	p, e := s.path("pending-login", account)
	if e != nil {
		return Credentials{}, e
	}
	id, e := UUID()
	if e != nil {
		return Credentials{}, e
	}
	claim := p + "." + id + ".claimed"
	if e = os.Rename(p, claim); e != nil {
		return Credentials{}, errors.New("no native login staged; run mcp-linkedin auth stage --account ALIAS locally")
	}
	data, e := readPrivate(claim, 16_384)
	removeErr := os.Remove(claim)
	syncErr := syncDir(filepath.Dir(p))
	if removeErr != nil || syncErr != nil {
		return Credentials{}, errors.New("could not consume staged login safely")
	}
	if e != nil {
		return Credentials{}, e
	}
	var record struct {
		Username, Password string
		CreatedAt          float64 `json:"created_at"`
	}
	if json.Unmarshal(data, &record) != nil {
		return Credentials{}, errors.New("invalid staged login; stage it again locally")
	}
	age := float64(time.Now().UnixNano())/1e9 - record.CreatedAt
	if age < 0 || age > 900 {
		return Credentials{}, errors.New("staged login expired; stage it again locally")
	}
	return NewCredentials(record.Username, record.Password)
}
func csrfFromSigned(signed int64) string {
	if signed == (-1 << 63) {
		signed = 1<<63 - 1
	} else if signed < 0 {
		signed = -signed
	}
	return fmt.Sprintf("ajax:%019d", signed)
}
func newCSRF() (string, error) {
	var b [8]byte
	if _, e := rand.Read(b[:]); e != nil {
		return "", errors.New("secure randomness unavailable")
	}
	return csrfFromSigned(int64(binary.BigEndian.Uint64(b[:]))), nil
}
func (s *Store) Login(ctx context.Context, account string, credentials Credentials, replace bool, provided *Device, transport http.RoundTripper) (Object, error) {
	if _, e := NewCredentials(credentials.username, credentials.password); e != nil {
		return nil, e
	}
	exists, e := s.Exists(account)
	if e != nil {
		return nil, e
	}
	if exists && !replace {
		return nil, errors.New("account already connected; explicit replacement is required")
	}
	if exists && provided == nil {
		session, e := s.Load(account)
		if e != nil {
			return nil, e
		}
		provided = &session.Device
	}
	device, e := s.AndroidDevice(account, provided)
	if e != nil {
		return nil, e
	}
	jar, _ := cookiejar.New(nil)
	httpClient := newHTTP(transport, jar)
	defer httpClient.CloseIdleConnections()
	csrf, e := newCSRF()
	if e != nil {
		return nil, e
	}
	u, _ := url.Parse(origin + "/uas/authenticate")
	jar.SetCookies(u, []*http.Cookie{{Name: "JSESSIONID", Value: csrf, Path: "/", Secure: true}})
	form := url.Values{"session_key": {credentials.username}, "session_password": {credentials.password}, "rememberMeOptIn": {"false"}}
	for _, cookie := range jar.Cookies(u) {
		if _, exists := form[cookie.Name]; !exists {
			form.Set(cookie.Name, cookie.Value)
		}
	}
	req, e := http.NewRequestWithContext(ctx, "POST", u.String(), strings.NewReader(form.Encode()))
	if e != nil {
		return nil, errors.New("could not construct native login request")
	}
	req.Header = device.Headers(true, false)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Csrf-Token", csrf)
	response, e := httpClient.Do(req)
	if e != nil {
		return nil, errors.New("native login network request failed; no automatic retry was made")
	}
	result, e := decodeResponse(response, 1_000_000)
	if e != nil {
		return nil, e
	}
	if result["challenge_url"] != nil || result["Challenge_id"] != nil {
		return nil, errors.New("native login requires account verification; no session saved")
	}
	if status, ok := result["login_result"]; ok && status != "" && status != "PASS" && status != nil {
		return nil, errors.New("native authentication did not pass; no session saved")
	}
	apiURL, _ := url.Parse(origin + apiPrefix + "me")
	cookies := map[string]string{}
	for _, cookie := range jar.Cookies(apiURL) {
		cookies[cookie.Name] = cookie.Value
	}
	session := Session{Schema: 1, Authentication: "android", Device: device, Cookies: cookies}
	client, e := NewClient(session, transport)
	if e != nil {
		return nil, e
	}
	defer client.Close()
	if _, e = client.Me(ctx); e != nil {
		return nil, e
	}
	if e = s.Save(account, session, replace); e != nil {
		return nil, e
	}
	return Object{"account": account, "connected": true, "authentication": "android", "authenticated_read": "passed", "route": "me"}, nil
}
func (s *Store) ConnectStaged(ctx context.Context, account string, replace bool, transport http.RoundTripper) (Object, error) {
	exists, e := s.Exists(account)
	if e != nil {
		return nil, e
	}
	if exists && !replace {
		return nil, errors.New("account already connected; explicit replacement is required")
	}
	credentials, e := s.ConsumeStaged(account)
	if e != nil {
		return nil, e
	}
	return s.Login(ctx, account, credentials, replace, nil, transport)
}
