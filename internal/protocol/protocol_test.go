package protocol

import (
	"reflect"
	"testing"
)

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

func TestParseInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantCmd  string
		wantArgs []string
		wantBool bool
	}{
		{name: "empty input", input: ""},
		{name: "empty input with newline", input: "\n"},
		{name: "just spaces", input: "      "},
		{
			name:     "valid cmd, no args",
			input:    "/help\n",
			wantCmd:  "/help",
			wantArgs: []string{"/help"},
			wantBool: true,
		},
		{
			name:     "valid cmd with args",
			input:    "/msg hello world\n",
			wantCmd:  "/msg",
			wantArgs: []string{"/msg", "hello", "world"},
			wantBool: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd, args, ok := ParseInput(tc.input)

			if cmd != tc.wantCmd {
				t.Fatalf("got cmd=%s, want %s", cmd, tc.wantCmd)
			}
			if !reflect.DeepEqual(args, tc.wantArgs) {
				t.Fatalf("got args=%v, want %v", args, tc.wantArgs)
			}
			if ok != tc.wantBool {
				t.Fatalf("TestParseInput bool: got %v, want %v", ok, tc.wantBool)
			}
		})
	}
}
