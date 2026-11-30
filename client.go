package linkedin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const origin = "https://www.linkedin.com"
const apiPrefix = "/voyager/api/"
const maxResponse = 5_000_000

type Object = map[string]any
type Client struct {
	http   *http.Client
	device Device
	csrf   string
}

// NewClient uses only the fixed LinkedIn origin. A custom transport is for embedding
// or offline tests; nil uses a direct TLS transport with no proxy or retries.
func NewClient(session Session, transport http.RoundTripper) (*Client, error) {
	if err := session.Validate(); err != nil {
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(origin)
	for k, v := range session.Cookies {
		jar.SetCookies(u, []*http.Cookie{{Name: k, Value: strings.Trim(v, "\""), Path: "/", Secure: true}})
	}
	return &Client{http: newHTTP(transport, jar), device: session.Device, csrf: strings.Trim(session.Cookies["JSESSIONID"], "\"")}, nil
}
func newHTTP(transport http.RoundTripper, jar http.CookieJar) *http.Client {
	if transport == nil {
		transport = &http.Transport{Proxy: nil, DisableKeepAlives: true, TLSHandshakeTimeout: 10 * time.Second, ResponseHeaderTimeout: 30 * time.Second}
	}
	return &http.Client{Transport: transport, Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}
func (c *Client) Close() { c.http.CloseIdleConnections() }

func decodeResponse(response *http.Response, limit int64) (Object, error) {
	defer response.Body.Close()
	if response.Header.Get("X-Li-Challenge-Url") != "" {
		return nil, errors.New("LinkedIn requires account verification; complete it directly in LinkedIn")
	}
	status := response.StatusCode
	if status >= 300 && status < 400 || status == 401 {
		return nil, errors.New("LinkedIn requires a fresh login or account verification; no redirect followed")
	}
	if status == 403 || status == 999 {
		return nil, errors.New("LinkedIn denied the request; inspect the account before trying again")
	}
	if status == 429 {
		return nil, errors.New("LinkedIn rate limited the account; stop requests and retry later manually")
	}
	if status < 200 || status >= 300 {
		return nil, fmt.Errorf("LinkedIn returned HTTP %d; inspect account access and route compatibility", status)
	}
	if status == 204 {
		return Object{"http_status": 204}, nil
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, errors.New("LinkedIn response could not be read; a write outcome may be uncertain")
	}
	if int64(len(data)) > limit {
		return nil, errors.New("LinkedIn response exceeded the size limit")
	}
	if !utf8.Valid(data) {
		return nil, errors.New("LinkedIn returned invalid JSON encoding")
	}
	var result Object
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil || result == nil {
		return nil, errors.New("LinkedIn returned no JSON object; inspect login and content negotiation")
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("LinkedIn returned invalid JSON data")
	}
	return result, nil
}

var safePath = regexp.MustCompile(`^[A-Za-z0-9_/%(),:.-]+$`)

func (c *Client) request(ctx context.Context, method, path, rawQuery string, body any, graphql bool) (Object, error) {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "..") || !safePath.MatchString(path) {
		return nil, errors.New("invalid protocol path")
	}
	decoded, err := url.PathUnescape(path)
	if err != nil || strings.Contains(decoded, "..") || strings.ContainsAny(decoded, "?#\\") || strings.Contains(decoded, "://") {
		return nil, errors.New("invalid protocol path")
	}
	u, err := url.Parse(origin + apiPrefix + path)
	if err != nil {
		return nil, errors.New("invalid protocol path")
	}
	u.RawQuery = rawQuery
	var reader io.Reader
	if body != nil {
		data, e := json.Marshal(body)
		if e != nil {
			return nil, errors.New("invalid JSON request")
		}
		if len(data) > maxResponse {
			return nil, errors.New("request exceeds size limit")
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), reader)
	if err != nil {
		return nil, errors.New("could not construct protocol request")
	}
	req.Header = c.device.Headers(false, graphql)
	req.Header.Set("Csrf-Token", c.csrf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	response, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("LinkedIn network request failed; a write may have completed; no automatic retry was made")
	}
	return decodeResponse(response, maxResponse)
}

func IdentityFromMe(payload Object) (Object, error) {
	data := payload
	if d, ok := payload["data"].(map[string]any); ok {
		data = d
	}
	recognized := func(p Object) bool {
		urn, ok := p["entityUrn"].(string)
		id, ok2 := p["publicIdentifier"].(string)
		return ok && ok2 && strings.HasPrefix(urn, "urn:li:") && id != ""
	}
	if profile, ok := data["miniProfile"].(map[string]any); ok && recognized(profile) {
		return profile, nil
	}
	if ref, ok := data["*miniProfile"].(string); ok {
		if included, ok := payload["included"].([]any); ok {
			for _, record := range included {
				if p, ok := record.(map[string]any); ok && p["entityUrn"] == ref && recognized(p) {
					return p, nil
				}
			}
		}
	}
	return nil, errors.New("me returned no recognized member identity; inspect login and route compatibility")
}
func (c *Client) Me(ctx context.Context) (Object, error) {
	result, err := c.request(ctx, "GET", "me", "", nil, false)
	if err != nil {
		return nil, err
	}
	_, err = IdentityFromMe(result)
	return result, err
}
func (c *Client) Profile(ctx context.Context, id string) (Object, error) {
	p, e := segment(id)
	if e != nil {
		return nil, e
	}
	return c.request(ctx, "GET", "identity/profiles/"+p+"/profileView", "", nil, false)
}
func page(start, count int) (string, error) {
	if start < 0 || count < 1 || count > 50 {
		return "", errors.New("start must be nonnegative and count must be 1–50")
	}
	return url.Values{"start": {strconv.Itoa(start)}, "count": {strconv.Itoa(count)}}.Encode(), nil
}
func (c *Client) Conversations(ctx context.Context, start, count int) (Object, error) {
	q, e := page(start, count)
	if e != nil {
		return nil, e
	}
	return c.request(ctx, "GET", "messaging/conversations", q, nil, false)
}
func (c *Client) Feed(ctx context.Context, start, count int) (Object, error) {
	q, e := page(start, count)
	if e != nil {
		return nil, e
	}
	return c.request(ctx, "GET", "feed/updates", q, nil, false)
}
func (c *Client) Messages(ctx context.Context, id string, before *int64) (Object, error) {
	p, e := segment(id)
	if e != nil {
		return nil, e
	}
	q := ""
	if before != nil {
		if *before < 0 {
			return nil, errors.New("timestamp must be nonnegative")
		}
		q = "createdBefore=" + strconv.FormatInt(*before, 10)
	}
	return c.request(ctx, "GET", "messaging/conversations/"+p+"/events", q, nil, false)
}

// CallOperation executes a resolved, extracted GraphQL variant. Requiredness and
// server availability remain unknown. This broad API is deliberately not an MCP tool.
func (c *Client) CallOperation(ctx context.Context, name string, variables Object) (Object, error) {
	op, e := FindOperation(name)
	if e != nil {
		return nil, e
	}
	return c.callOperation(ctx, op, variables)
}
func (c *Client) callOperation(ctx context.Context, op Operation, variables Object) (Object, error) {
	if op.TransportStatus == "ambiguous" {
		return nil, errors.New("operation HTTP method is ambiguous in a multi-query source method; targeted review is required before dispatch")
	}
	if variables == nil {
		variables = Object{}
	}
	allowed := map[string]bool{}
	for _, v := range op.Variables {
		allowed[v.Name] = true
	}
	for k := range variables {
		if !allowed[k] {
			return nil, errors.New("variable is not in the extracted operation contract")
		}
	}
	var result Object
	var err error
	switch op.Method {
	case "GET":
		q, e := GraphQLQuery(op.QueryID, op.Name, variables)
		if e != nil {
			return nil, e
		}
		result, err = c.request(ctx, "GET", "graphql", q, nil, true)
	case "POST":
		result, err = c.request(ctx, "POST", "graphql", "", Object{"queryId": op.QueryID, "queryName": op.Name, "variables": variables}, true)
	default:
		return nil, errors.New("operation transport is not established")
	}
	if err != nil {
		return nil, err
	}
	if hasErrors(result) {
		return nil, errors.New("LinkedIn GraphQL reported an error; inspect query compatibility and account access")
	}
	return result, nil
}
func hasErrors(result Object) bool {
	v, ok := result["errors"]
	if !ok || v == nil {
		return false
	}
	if a, ok := v.([]any); ok {
		return len(a) > 0
	}
	return true
}
func (c *Client) messengerQuery(ctx context.Context, key string, variables Object) (Object, error) {
	contract := protocol.Messenger[key]
	result, err := c.CallOperation(ctx, contract.ID+"#"+contract.Name, variables)
	if err != nil {
		return nil, err
	}
	data, _ := result["data"].(map[string]any)
	collection, _ := data[contract.Field].(map[string]any)
	_, a := collection["elements"].([]any)
	_, b := collection["*elements"].([]any)
	if !a && !b {
		return nil, errors.New("LinkedIn returned no recognized Messenger collection; inspect query compatibility")
	}
	return result, nil
}

var categoryPattern = regexp.MustCompile(`^[A-Z_]{1,40}$`)

func (c *Client) MessengerConversations(ctx context.Context, mailbox string, count int, category string, next *string, before *int64) (Object, error) {
	if _, e := page(0, count); e != nil {
		return nil, e
	}
	if !validURN(mailbox, false) || !categoryPattern.MatchString(category) {
		return nil, errors.New("invalid mailbox URN or category")
	}
	vars := Object{"mailboxUrn": mailbox, "count": count, "category": category}
	if next != nil {
		vars["nextCursor"] = *next
	}
	if before != nil {
		if *before < 0 {
			return nil, errors.New("timestamp must be nonnegative")
		}
		vars["lastUpdatedBefore"] = *before
	}
	return c.messengerQuery(ctx, "conversations", vars)
}
func (c *Client) MessengerMessages(ctx context.Context, conversation string, count int, next, prev *string) (Object, error) {
	if _, e := page(0, count); e != nil {
		return nil, e
	}
	if !validURN(conversation, true) {
		return nil, errors.New("invalid Messenger conversation URN")
	}
	vars := Object{"conversationUrn": conversation, "count": count}
	if next != nil {
		vars["nextCursor"] = *next
	}
	if prev != nil {
		vars["prevCursor"] = *prev
	}
	return c.messengerQuery(ctx, "messages", vars)
}
func messageText(text string) error {
	if !utf8.ValidString(text) || strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > 8000 {
		return errors.New("message must contain 1–8000 characters of nonempty text")
	}
	return nil
}
func (c *Client) SendMessage(ctx context.Context, conversation, text, token string) (Object, error) {
	p, err := segment(conversation)
	if err != nil {
		return nil, err
	}
	if err = messageText(text); err != nil {
		return nil, err
	}
	if !uuidField.MatchString(token) {
		return nil, errors.New("invalid origin token")
	}
	result, err := c.request(ctx, "POST", "messaging/conversations/"+p+"/events", "action=create", Object{"eventCreate": Object{"value": Object{"com.linkedin.voyager.messaging.create.MessageCreate": Object{"body": text}}, "originToken": token}, "dedupeByClientGeneratedToken": true}, false)
	if err != nil {
		return nil, err
	}
	value := ackValue(result)
	urn, _ := value["eventUrn"].(string)
	if !strings.HasPrefix(urn, "urn:li:") {
		return nil, errors.New("no recognized message acknowledgement; outcome is uncertain")
	}
	return result, nil
}
func ackValue(result Object) Object {
	if value, ok := result["value"].(map[string]any); ok {
		return value
	}
	return result
}
func (c *Client) SendMessengerMessage(ctx context.Context, mailbox, conversation, text, token, tracking string) (Object, error) {
	if !validURN(mailbox, false) || !validURN(conversation, true) || !uuidField.MatchString(token) {
		return nil, errors.New("invalid mailbox, conversation, or origin token")
	}
	if err := messageText(text); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(tracking) != 16 {
		return nil, errors.New("invalid Messenger tracking identifier")
	}
	for _, r := range tracking {
		if r > 255 {
			return nil, errors.New("invalid Messenger tracking identifier")
		}
	}
	result, err := c.request(ctx, "POST", "voyagerMessagingDashMessengerMessages", "action=createMessage", Object{"mailboxUrn": mailbox, "message": Object{"conversationUrn": conversation, "originToken": token, "body": Object{"text": text, "attributes": []any{}}, "renderContentUnions": []any{}}, "trackingId": tracking, "dedupeByClientGeneratedToken": true}, false)
	if err != nil {
		return nil, err
	}
	value := ackValue(result)
	urn, _ := value["entityUrn"].(string)
	if !strings.HasPrefix(urn, "urn:li:msg_message:") {
		return nil, errors.New("no recognized Messenger acknowledgement; outcome is uncertain")
	}
	if ack, ok := value["conversationUrn"]; ok && ack != conversation {
		return nil, errors.New("Messenger acknowledgement conversation mismatch; outcome is uncertain")
	}
	return result, nil
}
