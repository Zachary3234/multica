package lark

import "testing"

func TestExtractCardContent(t *testing.T) {
	for _, tt := range []struct{ raw, want string }{
		{`{"body":{"elements":[{"content":"**hello**"}]}}`, "**hello**"},
		{`{"elements":[{"tag":"div","text":{"content":"hello"}}]}`, "hello"},
		{`{"elements":[{"tag":"markdown","content":"hello"}]}`, "hello"},
		{`{"elements":[{"content":"请升级至最新版本客户端，以查看内容"}]}`, ""},
		{`{"elements":[{"content":"  "}]}`, ""},
		{`{"unknown":"hello"}`, ""},
		{`invalid`, ""},
	} {
		if got := extractCardContent(tt.raw); got != tt.want {
			t.Errorf("%s: got %q want %q", tt.raw, got, tt.want)
		}
	}
}
