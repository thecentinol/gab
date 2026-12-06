package protocol

import "testing"

func TestEncodeDecodeRoundTrip(t *testing.T) {
	tests := []Message{
		{Kind: KindNotice, Text: "welcome to #general"},
		{Kind: KindErr, Text: "unknown command: /foo"},
		{Kind: KindQuit, Text: "connection closed"},
		{Kind: KindMsg, From: "john", Text: "hello there"},
	}

	for _, want := range tests {
		got := Decode(want.Encode())
		if got.Kind != want.Kind || got.From != want.From || got.Text != want.Text {
			t.Errorf("round trip: got %+v, want %+v", got, want)
		}
	}
}

func TestEncodeSanitizesPayload(t *testing.T) {
	got := Message{Kind: KindMsg, From: "jo\thn", Text: "hi\nthere\x1b[2J"}.Encode()

	if Decode(got).From != "jo hn" {
		t.Errorf("tab not sanitized: %q", Decode(got).From)
	}

	decoded := Decode(got)
	if decoded.Text != "hi there[2J" {
		t.Errorf("control bytes not sanitized: %q", decoded.Text)
	}
}

func TestDecodePlainLine(t *testing.T) {
	got := Decode("just some text")

	if got.Kind != "" || got.Text != "just some text" {
		t.Errorf("got %+v, want empty kind with text preserved", got)
	}
}
