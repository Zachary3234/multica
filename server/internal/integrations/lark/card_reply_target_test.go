package lark

import (
	"github.com/jackc/pgx/v5/pgtype"
	"testing"
)

func TestCardActionCannotUseSyntheticReplyTarget(t *testing.T) {
	target := threadReplyTarget(ChatSessionBinding{LastMessageID: pgtype.Text{String: "card-action:event", Valid: true}})
	if target.IsSet() {
		t.Fatalf("synthetic target escaped: %+v", target)
	}
}
