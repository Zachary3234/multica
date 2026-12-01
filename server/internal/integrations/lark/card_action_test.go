package lark

import "testing"

func TestCardActionEventIdentity(t *testing.T) {
	a, err := decodeCardAction([]byte(`{"header":{"event_id":"evt","app_id":"app"},"event":{"operator":{"open_id":"user"},"context":{"open_message_id":"card","open_chat_id":"chat"},"action":{"tag":"button","value":{"label":"确认"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	m := a.input()
	if m.MessageID != "card-action:evt" || m.SenderOpenID != "user" || !m.AddressedToBot {
		t.Fatalf("%+v", m)
	}
	if _, err := decodeCardAction([]byte("{}")); err == nil {
		t.Fatal("missing identity accepted")
	}
}
