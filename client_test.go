package linkedin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}
func document(t *testing.T, path string, target any) {
	t.Helper()
	data, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, target); e != nil {
		t.Fatal(e)
	}
}
func spec(t *testing.T) Object {
	t.Helper()
	var result Object
	document(t, "docs/api/contracts.json", &result)
	return result
}
func golden(t *testing.T) Object {
	t.Helper()
	var result Object
	document(t, "docs/api/contracts/wire-cases.json", &result)
	return result
}
func testSession(t *testing.T) Session {
	t.Helper()
	device, e := DefaultDevice()
	if e != nil {
		t.Fatal(e)
	}
	device.InstallationID = "00000000-0000-4000-8000-000000000001"
	return Session{Schema: 1, Authentication: "android", Device: device, Cookies: map[string]string{"li_at": "synthetic-test-session", "JSESSIONID": "ajax:0123456789012345678"}}
}
func testClient(t *testing.T, transport roundTrip) *Client {
	t.Helper()
	client, e := NewClient(testSession(t), transport)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(client.Close)
	return client
}
func requireError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
}

const meJSON = `{"data":{"*miniProfile":"urn:li:fs_miniProfile:TEST"},"included":[{"entityUrn":"urn:li:fs_miniProfile:TEST","publicIdentifier":"test-member","largeInteger":9007199254740993}]}`

func TestUA01ContentNegotiationAndUA02DeviceIdentity(t *testing.T) {
	contract := spec(t)
	ua := contract["user_agents"].(map[string]any)
	headers := contract["headers"].(map[string]any)
	content := contract["content_negotiation"].(map[string]any)
	device := testSession(t).Device
	for _, auth := range []bool{true, false} {
		for _, graphql := range []bool{true, false} {
			h := device.Headers(auth, graphql)
			if auth {
				if h.Get("User-Agent") != ua["auth"] || h.Get("X-LI-User-Agent") != ua["auth_phone_example"] {
					t.Fatal("authentication UA differs from reviewed contract")
				}
			} else {
				if h.Get("User-Agent") != ua["voyager_phone_example"] {
					t.Fatalf("wrong Cronet UA: %s", h.Get("User-Agent"))
				}
				accept := content["api_accept"]
				if graphql {
					accept = content["graphql_accept"]
				}
				if h.Get("Accept") != accept {
					t.Fatal("incorrect JSON negotiation")
				}
				if h.Get("x-restli-symbol-table-name") != headers["symbol_table"].(map[string]any)["value"] {
					t.Fatal("symbol table does not match extracted build")
				}
			}
			if h.Get("X-UDID") != device.InstallationID {
				t.Fatal("installation identity changed")
			}
			var track Object
			if e := json.Unmarshal([]byte(h.Get("X-LI-Track")), &track); e != nil {
				t.Fatal(e)
			}
			for key, want := range (Object{"osName": "Android OS", "osVersion": "36", "clientVersion": "4.1.1276", "clientMinorVersion": float64(218400), "model": "Xiaomi_24116RACCG", "dpi": "xhdpi", "displayDensity": 2.8125, "deviceId": device.InstallationID, "timezoneOffset": float64(-4), "timezone": "America/Santo_Domingo"}) {
				if track[key] != want {
					t.Errorf("tracking %s = %v, want %v", key, track[key], want)
				}
			}
			if _, ok := track["mpVersion"]; ok {
				t.Fatal("invented unknown mpVersion")
			}
			if _, ok := track["carrier"]; ok {
				t.Fatal("invented carrier")
			}
		}
	}
	device.Model = ""
	device.BuildID = ""
	if strings.Contains(device.UserAgent(false), "; ;") || strings.Contains(device.UserAgent(false), "Build/") {
		t.Fatal("empty optional UA clauses were included")
	}
}
func TestENC01IndependentRestLiFixtures(t *testing.T) {
	for i, item := range golden(t)["restli"].([]any) {
		fixture := item.(map[string]any)
		actual, e := RestLi(fixture["variables"])
		if e != nil || actual != fixture["encoded"] {
			t.Errorf("fixture %d: %q, %v; want %q", i, actual, e, fixture["encoded"])
		}
	}
	for _, v := range []any{nil, math.NaN(), math.Inf(1), json.Number("NaN"), json.Number("1,other:2"), Object{"invalid:key": true}, Object{"x": nil}} {
		_, e := RestLi(v)
		requireError(t, e)
	}
	nested := any("end")
	for range 70 {
		nested = []any{nested}
	}
	_, e := RestLi(nested)
	requireError(t, e)
	if _, e := RestLi(json.Number("9007199254740993")); e != nil {
		t.Fatal("large valid JSON integer lost", e)
	}
}
func TestMessengerGoldenQuery(t *testing.T) {
	fixture := golden(t)["messenger_query"].(map[string]any)
	client := testClient(t, func(r *http.Request) (*http.Response, error) {
		if r.Method != fixture["expected_method"] || r.URL.Path != fixture["expected_path"] || r.URL.RawQuery != fixture["expected_raw_query"] {
			t.Errorf("wire request differs from independently reviewed example: %s %s", r.Method, r.URL.String())
		}
		if r.Header.Get("Csrf-Token") != "ajax:0123456789012345678" {
			t.Error("wrong CSRF")
		}
		return response(200, `{"data":{"messengerConversationsByCategory":{"*elements":[]}},"included":[]}`), nil
	})
	_, e := client.MessengerConversations(context.Background(), fixture["mailbox_urn"].(string), int(fixture["count"].(float64)), fixture["category"].(string), nil, nil)
	if e != nil {
		t.Fatal(e)
	}
}

// The oracle is the extracted on-disk catalog, not Operations/FindOperation or
// the implementation's encoding helpers. Each declared variable is exercised.
func TestAllResolvedGraphQLContracts(t *testing.T) {
	var catalog []struct {
		ID       string `json:"query_id"`
		Variants []struct {
			Name            string `json:"query_name"`
			Method          string `json:"method"`
			TransportStatus string `json:"transport_status"`
			Variables       []struct {
				Name string `json:"name"`
			} `json:"variables"`
		} `json:"variants"`
	}
	document(t, "docs/api/operations.json", &catalog)
	count := 0
	getCount, postCount := 0, 0
	for _, record := range catalog {
		for _, variant := range record.Variants {
			count++
			t.Run(strconv.Itoa(count)+"_"+variant.Name, func(t *testing.T) {
				vars := Object{}
				parts := []string{}
				for _, v := range variant.Variables {
					if _, exists := vars[v.Name]; exists {
						continue
					}
					vars[v.Name] = "a,b% c"
					parts = append(parts, v.Name+":a%2Cb%25%20c")
				}
				sort.Strings(parts)
				client := testClient(t, func(r *http.Request) (*http.Response, error) {
					if variant.TransportStatus == "ambiguous" {
						t.Fatal("unresolved operation reached network")
					}
					if r.Method != variant.Method || r.URL.Path != "/voyager/api/graphql" {
						t.Fatalf("wrong operation transport: %s %s", r.Method, r.URL.Path)
					}
					if r.Header.Get("Accept") != "application/vnd.linkedin.mobile.debug+json+gql" || r.Header.Get("x-li-graphql-pegasus-client") != "true" {
						t.Fatal("missing GraphQL negotiation")
					}
					if variant.Method == "GET" {
						want := "queryId=" + record.ID + "&queryName=" + variant.Name + "&variables=(" + strings.Join(parts, ",") + ")"
						if r.URL.RawQuery != want {
							t.Fatalf("GET does not match catalog contract\ngot  %s\nwant %s", r.URL.RawQuery, want)
						}
					} else {
						var body Object
						if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
							t.Fatal(e)
						}
						if !reflect.DeepEqual(body, Object{"queryId": record.ID, "queryName": variant.Name, "variables": vars}) {
							t.Fatalf("mutation body differs from catalog contract: %#v", body)
						}
						if r.Header.Get("Content-Type") != "application/json" {
							t.Fatal("wrong mutation content type")
						}
					}
					return response(200, `{"data":{},"included":[]}`), nil
				})
				_, e := client.CallOperation(context.Background(), record.ID+"#"+variant.Name, vars)
				if variant.TransportStatus == "ambiguous" {
					requireError(t, e)
				} else if e != nil {
					t.Fatal(e)
				}
			})
			if variant.Method == "GET" {
				getCount++
			} else {
				postCount++
			}
		}
	}
	if count != 587 || len(catalog) != 884 || getCount == 0 || postCount == 0 {
		t.Fatalf("extraction coverage changed: %d variants, %d IDs, %d GET %d POST; review spec before updating tests", count, len(catalog), getCount, postCount)
	}
}

func TestREAD01MemberIdentityAndNormalizedRecords(t *testing.T) {
	client := testClient(t, func(*http.Request) (*http.Response, error) { return response(200, meJSON), nil })
	payload, e := client.Me(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	identity, e := IdentityFromMe(payload)
	if e != nil {
		t.Fatal(e)
	}
	if identity["largeInteger"] != json.Number("9007199254740993") {
		t.Fatal("large integer lost")
	}
	if _, ok := payload["included"]; !ok {
		t.Fatal("normalized records lost")
	}
	for _, body := range []string{`{}`, `{"miniProfile":{}}`, `{"data":{"*miniProfile":"urn:li:other"},"included":[{"entityUrn":"urn:li:different","publicIdentifier":"wrong"}]}`, `{"miniProfile":{"entityUrn":9,"publicIdentifier":true}}`} {
		var p Object
		json.Unmarshal([]byte(body), &p)
		_, e := IdentityFromMe(p)
		requireError(t, e)
	}
	var embedded Object
	json.Unmarshal([]byte(`{"miniProfile":{"entityUrn":"urn:li:fs_miniProfile:A","publicIdentifier":"a"}}`), &embedded)
	if _, e = IdentityFromMe(embedded); e != nil {
		t.Fatal(e)
	}
}
func TestREAD02RejectGraphQLErrorsOrMissingCollection(t *testing.T) {
	for _, body := range []string{`{"errors":[{"message":"PRIVATE_BODY"}]}`, `{"data":{"messengerMessagesByConversation":{}}}`, `{"data":{"messengerMessagesByConversation":{"elements":false}}}`, `{}`} {
		t.Run(body, func(t *testing.T) {
			client := testClient(t, func(*http.Request) (*http.Response, error) { return response(200, body), nil })
			_, e := client.MessengerMessages(context.Background(), "urn:li:msg_conversation:TEST", 20, nil, nil)
			requireError(t, e)
			if strings.Contains(e.Error(), "PRIVATE_BODY") {
				t.Fatal("private GraphQL error leaked")
			}
		})
	}
}
func TestHTTP01RejectPathsAndBadIdentifiersBeforeNetwork(t *testing.T) {
	client := testClient(t, func(*http.Request) (*http.Response, error) { t.Fatal("invalid input reached network"); return nil, nil })
	for _, path := range []string{"/me", "https://example.com", "../me", "%2e%2e/me", "me?x=1", "me#fragment", "me\\x", "me/%3fsecret", "me/%zz"} {
		_, e := client.request(context.Background(), "GET", path, "", nil, false)
		requireError(t, e)
	}
	for _, id := range []string{"https://linkedin.com/in/example", "../example", "a/b", "a?b", "", "a\nb"} {
		_, e := client.Profile(context.Background(), id)
		requireError(t, e)
	}
	for _, n := range []int{0, -1, 51} {
		_, e := client.Feed(context.Background(), 0, n)
		requireError(t, e)
	}
	if _, e := client.CallOperation(context.Background(), "inventedQuery", nil); e == nil {
		t.Fatal("unknown query accepted")
	}
	for _, urn := range []string{"urn:li:msg_conversation:", "https://linkedin.com/anything", "urn:li:other:TEST"} {
		_, e := client.MessengerMessages(context.Background(), urn, 20, nil, nil)
		requireError(t, e)
	}
	if _, e := client.SendMessengerMessage(context.Background(), "urn:li:fsd_profile:TEST", "urn:li:msg_conversation:TEST", "text", "invalid-origin", "invalid-tracking"); e == nil {
		t.Fatal("invalid send identifiers accepted")
	}
}
func TestHTTP02AndHTTP04DenialDoesNotRetryOrLeak(t *testing.T) {
	for _, item := range golden(t)["denial_statuses"].([]any) {
		status := int(item.(float64))
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			calls := 0
			client := testClient(t, func(*http.Request) (*http.Response, error) {
				calls++
				r := response(status, `{"secret":"PRIVATE_BODY"}`)
				r.Header.Set("Location", "https://example.com/PRIVATE_URL")
				return r, nil
			})
			_, e := client.Me(context.Background())
			requireError(t, e)
			if calls != 1 {
				t.Fatal("denial retried")
			}
			if strings.Contains(e.Error(), "PRIVATE") {
				t.Fatal("private response leaked")
			}
		})
	}
	client := testClient(t, func(*http.Request) (*http.Response, error) { return nil, errors.New("PRIVATE_TRANSPORT_SECRET") })
	_, e := client.Me(context.Background())
	requireError(t, e)
	if strings.Contains(e.Error(), "PRIVATE") {
		t.Fatal("transport error leaked")
	}
}
func TestHTTP03ResponseBoundsAndChallenge(t *testing.T) {
	cases := []struct {
		name, body string
		challenge  bool
	}{{"oversized", `{"value":"` + strings.Repeat("a", 5_000_000) + `"}`, false}, {"trailing", "{} {}", false}, {"invalid-json", "<html>PRIVATE_BODY</html>", false}, {"challenge", "{}", true}, {"invalid-utf8", "{\"x\":\"\xff\"}", false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := testClient(t, func(*http.Request) (*http.Response, error) {
				r := response(200, tc.body)
				if tc.challenge {
					r.Header.Set("X-Li-Challenge-Url", "PRIVATE_CHALLENGE")
				}
				return r, nil
			})
			_, e := client.request(context.Background(), "GET", "me", "", nil, false)
			requireError(t, e)
			if strings.Contains(e.Error(), "PRIVATE") {
				t.Fatal("private response leaked")
			}
		})
	}
}
func TestWRITE03MessengerGoldenBodyAndAcknowledgement(t *testing.T) {
	fixture := golden(t)["message"].(map[string]any)
	conversation := fixture["conversation_urn"].(string)
	client := testClient(t, func(r *http.Request) (*http.Response, error) {
		if r.Method != fixture["expected_method"] || r.URL.Path != fixture["expected_path"] || r.URL.RawQuery != fixture["expected_query"] {
			t.Error("message wire route differs from reviewed fixture")
		}
		var body Object
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Fatal(e)
		}
		message := body["message"].(map[string]any)
		if !reflect.DeepEqual(message["body"], fixture["expected_message_body"]) {
			t.Error("text was changed or body differs from fixture")
		}
		if body["dedupeByClientGeneratedToken"] != true || len([]rune(body["trackingId"].(string))) != 16 || message["conversationUrn"] != conversation {
			t.Error("incorrect send envelope")
		}
		return response(200, `{"value":{"entityUrn":"urn:li:msg_message:ACK","conversationUrn":"`+conversation+`"}}`), nil
	})
	tracking := string([]rune{0, 255, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14})
	_, e := client.SendMessengerMessage(context.Background(), fixture["mailbox_urn"].(string), conversation, fixture["text"].(string), "00000000-0000-4000-8000-000000000002", tracking)
	if e != nil {
		t.Fatal(e)
	}
	for _, body := range []string{`{}`, `{"value":{"entityUrn":"urn:li:fs_profile:NOT_MESSAGE"}}`, `{"value":{"entityUrn":"urn:li:msg_message:X","conversationUrn":"urn:li:msg_conversation:OTHER"}}`} {
		bad := testClient(t, func(*http.Request) (*http.Response, error) { return response(200, body), nil })
		_, e := bad.SendMessengerMessage(context.Background(), "urn:li:fsd_profile:TEST", conversation, "text", "00000000-0000-4000-8000-000000000002", tracking)
		requireError(t, e)
	}
}
func TestLegacyRoutesAgainstSpecification(t *testing.T) {
	requests := spec(t)["requests"].(map[string]any)
	tests := []struct {
		key, path string
		call      func(*Client) (Object, error)
	}{
		{"profile", "/voyager/api/identity/profiles/test-member/profileView", func(c *Client) (Object, error) { return c.Profile(context.Background(), "test-member") }},
		{"feed", "", func(c *Client) (Object, error) { return c.Feed(context.Background(), 3, 10) }},
		{"legacy_conversations", "", func(c *Client) (Object, error) { return c.Conversations(context.Background(), 0, 20) }},
		{"legacy_messages", "/voyager/api/messaging/conversations/123/events", func(c *Client) (Object, error) {
			before := int64(1234)
			return c.Messages(context.Background(), "123", &before)
		}},
		{"legacy_send", "/voyager/api/messaging/conversations/123/events", func(c *Client) (Object, error) {
			return c.SendMessage(context.Background(), "123", "hello", "00000000-0000-4000-8000-000000000002")
		}},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			contract := requests[tc.key].(map[string]any)
			path := tc.path
			if path == "" {
				path = contract["path"].(string)
			}
			client := testClient(t, func(r *http.Request) (*http.Response, error) {
				if r.Method != contract["method"] || r.URL.Path != path {
					t.Errorf("route differs from spec: %s %s", r.Method, r.URL.Path)
				}
				if tc.key == "feed" && r.URL.Query().Get("start") != "3" {
					t.Error("page start lost")
				}
				if tc.key == "legacy_messages" && r.URL.Query().Get("createdBefore") != "1234" {
					t.Error("cursor lost")
				}
				if tc.key == "legacy_send" {
					if r.URL.RawQuery != "action=create" {
						t.Error("wrong create action")
					}
					return response(200, `{"value":{"eventUrn":"urn:li:fs_event:ACK"}}`), nil
				}
				return response(200, `{"elements":[]}`), nil
			})
			if _, e := tc.call(client); e != nil {
				t.Fatal(e)
			}
		})
	}
}
func TestCSRFSignEdgeCases(t *testing.T) {
	for _, n := range []int64{0, -1, 1, math.MinInt64, math.MaxInt64} {
		value := csrfFromSigned(n)
		if !regexp.MustCompile(spec(t)["requests"].(map[string]any)["native_login"].(map[string]any)["csrf_pattern"].(string)).MatchString(value) {
			t.Fatal("CSRF token does not match native contract", value)
		}
	}
	if csrfFromSigned(math.MinInt64) != fmt.Sprintf("ajax:%019d", int64(math.MaxInt64)) {
		t.Fatal("MIN_VALUE must map to MAX_VALUE")
	}
}
