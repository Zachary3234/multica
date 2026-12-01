package lark

import (
	"encoding/json"
	"errors"
	"fmt"
)

// CardAction preserves the independent callback wire contract.
type CardAction struct {
	EventID, OpenMessageID, OpenChatID, OperatorOpenID, ActionTag string
	ActionValue, FormValue                                        json.RawMessage
	AppID                                                         string
}

func decodeCardAction(payload []byte) (CardAction, error) {
	var env struct {
		Header larkEventHeader
		Event  struct {
			Operator struct {
				OpenID string `json:"open_id"`
			}
			Context struct {
				Message string `json:"open_message_id"`
				Chat    string `json:"open_chat_id"`
			}
			Action struct {
				Tag   string
				Value json.RawMessage
				Form  json.RawMessage `json:"form_value"`
			}
		}
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		return CardAction{}, err
	}
	e := env.Event
	a := CardAction{env.Header.EventID, e.Context.Message, e.Context.Chat, e.Operator.OpenID, e.Action.Tag, e.Action.Value, e.Action.Form, env.Header.AppID}
	if a.EventID == "" || a.OpenChatID == "" || a.OperatorOpenID == "" {
		return a, errors.New("card action missing identity")
	}
	return a, nil
}
func (a CardAction) input() InboundMessage {
	body := fmt.Sprintf("用户 %s 点击了卡片按钮（%s），value=%s，form=%s", a.OperatorOpenID, a.ActionTag, a.ActionValue, a.FormValue)
	// Existing durable channel dedup keys on message ID. Namespace the event
	// ID so retries dedup while separate clicks on one card remain distinct.
	return InboundMessage{EventID: a.EventID, EventType: "card.action.trigger", AppID: a.AppID, MessageID: "card-action:" + a.EventID, ChatID: ChatID(a.OpenChatID), ChatType: ChatTypeGroup, SenderOpenID: OpenID(a.OperatorOpenID), MessageType: "text", Body: body, CommandBody: body, AddressedToBot: true}
}
