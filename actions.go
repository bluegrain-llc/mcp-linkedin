package linkedin

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type Actions struct {
	Store     *Store
	Transport http.RoundTripper
}
type action struct {
	ID           string `json:"action_id"`
	Account      string `json:"account"`
	State        string `json:"state"`
	Operation    string `json:"operation"`
	Fingerprint  string `json:"session_fingerprint"`
	Created      int64  `json:"created_at"`
	Mailbox      string `json:"mailbox_urn,omitempty"`
	Conversation string `json:"conversation"`
	Text         string `json:"text"`
	OriginToken  string `json:"origin_token"`
	TrackingID   string `json:"tracking_id,omitempty"`
	Result       Object `json:"result,omitempty"`
}

func (a *Actions) path(id string) (string, error) {
	if !uuidField.MatchString(id) {
		return "", errors.New("invalid action ID")
	}
	dir, e := a.Store.dir("actions-v1")
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, id+".json"), nil
}
func (a *Actions) load(account, id string) (action, error) {
	if e := accountName(account); e != nil {
		return action{}, e
	}
	p, e := a.path(id)
	if e != nil {
		return action{}, e
	}
	data, e := readPrivate(p, maxResponse+64000)
	if e != nil {
		return action{}, errors.New("action not found or private journal unreadable")
	}
	var record action
	if json.Unmarshal(data, &record) != nil || record.ID != id || record.Account != account {
		return action{}, errors.New("action does not belong to this account or journal is invalid")
	}
	return record, nil
}
func review(record action) Object {
	return Object{"account": record.Account, "action_id": record.ID, "state": record.State, "operation": record.Operation, "conversation": record.Conversation, "mailbox_urn": record.Mailbox, "text": record.Text, "created_at": record.Created, "expires_at": record.Created + 900, "result": record.Result}
}
func (a *Actions) PrepareMessage(account, conversation, text string) (Object, error) {
	if _, e := segment(conversation); e != nil {
		return nil, e
	}
	return a.prepare(account, "legacy_message", "", conversation, text)
}
func (a *Actions) PrepareMessengerMessage(account, mailbox, conversation, text string) (Object, error) {
	if !validURN(mailbox, false) || !validURN(conversation, true) {
		return nil, errors.New("invalid mailbox or conversation URN")
	}
	return a.prepare(account, "messenger_message", mailbox, conversation, text)
}
func (a *Actions) prepare(account, operation, mailbox, conversation, text string) (Object, error) {
	if e := messageText(text); e != nil {
		return nil, e
	}
	session, e := a.Store.Load(account)
	if e != nil {
		return nil, e
	}
	id, e := UUID()
	if e != nil {
		return nil, e
	}
	token, e := UUID()
	if e != nil {
		return nil, e
	}
	tracking, e := UUID()
	if e != nil {
		return nil, e
	}
	b, e := hex.DecodeString(strings.ReplaceAll(tracking, "-", ""))
	if e != nil {
		return nil, errors.New("could not create tracking identifier")
	}
	runes := make([]rune, len(b))
	for i, v := range b {
		runes[i] = rune(v)
	}
	record := action{ID: id, Account: account, State: "prepared", Operation: operation, Fingerprint: session.Fingerprint(), Created: time.Now().Unix(), Mailbox: mailbox, Conversation: conversation, Text: text, OriginToken: token, TrackingID: string(runes)}
	path, e := a.path(id)
	if e != nil {
		return nil, e
	}
	if e = writePrivate(path, record); e != nil {
		return nil, e
	}
	return review(record), nil
}
func (a *Actions) Status(account, id string) (Object, error) {
	record, e := a.load(account, id)
	if e != nil {
		return nil, e
	}
	return review(record), nil
}
func (a *Actions) claim(account, id string) (action, Session, error) {
	if !uuidField.MatchString(id) {
		return action{}, Session{}, errors.New("invalid action ID")
	}
	unlock, e := a.Store.lock("action-" + id)
	if e != nil {
		return action{}, Session{}, e
	}
	defer unlock()
	record, e := a.load(account, id)
	if e != nil {
		return action{}, Session{}, e
	}
	if record.State == "succeeded" {
		return record, Session{}, nil
	}
	if record.State != "prepared" {
		return action{}, Session{}, errors.New("action was already dispatched; outcome may be uncertain; inspect LinkedIn before preparing a replacement")
	}
	age := time.Now().Unix() - record.Created
	if age < 0 || age > 900 {
		return action{}, Session{}, errors.New("prepared action expired")
	}
	session, e := a.Store.Load(account)
	if e != nil {
		return action{}, Session{}, e
	}
	if record.Fingerprint != session.Fingerprint() {
		return action{}, Session{}, errors.New("account session changed; prepare a new action after reviewing the conversation")
	}
	if record.Operation != "legacy_message" && record.Operation != "messenger_message" {
		return action{}, Session{}, errors.New("unknown prepared operation")
	}
	record.State = "dispatched"
	path, e := a.path(id)
	if e != nil {
		return action{}, Session{}, e
	}
	if e = writePrivate(path, record); e != nil {
		return action{}, Session{}, e
	}
	return record, session, nil
}
func (a *Actions) Execute(ctx context.Context, account, id string) (Object, error) {
	record, session, e := a.claim(account, id)
	if e != nil {
		return nil, e
	}
	if record.State == "succeeded" {
		return review(record), nil
	}
	client, e := NewClient(session, a.Transport)
	if e != nil {
		return nil, e
	}
	defer client.Close()
	var result Object
	if record.Operation == "messenger_message" {
		result, e = client.SendMessengerMessage(ctx, record.Mailbox, record.Conversation, record.Text, record.OriginToken, record.TrackingID)
	} else {
		result, e = client.SendMessage(ctx, record.Conversation, record.Text, record.OriginToken)
	}
	if e != nil {
		return nil, e
	} // Durable dispatched state survives every uncertain outcome.
	unlock, e := a.Store.lock("action-" + id)
	if e != nil {
		return nil, e
	}
	defer unlock()
	record.State = "succeeded"
	record.Result = result
	path, e := a.path(id)
	if e != nil {
		return nil, e
	}
	if e = writePrivate(path, record); e != nil {
		return nil, e
	}
	return review(record), nil
}
