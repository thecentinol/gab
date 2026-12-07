package main

import (
	"bufio"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestReadInputLimitedEmptyInput(t *testing.T) {
	cmd, args, err := readInputLimited(bufio.NewReader(strings.NewReader("\n")))
	if err != nil {
		t.Fatalf("empty line: unexpected error %v", err)
	}

	if cmd != "" || args != nil {
		t.Fatalf("empty line: got cmd %q args %v, want zero values", cmd, args)
	}
}

func TestReadInputLimited(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantArgs []string
		wantErr  error
	}{
		{
			name:     "valid command with no args",
			input:    "/help\n",
			wantArgs: []string{"/help"},
			wantErr:  nil,
		},
		{
			name:     "valid command with args",
			input:    "/join #general\n",
			wantArgs: []string{"/join", "#general"},
			wantErr:  nil,
		},
		{
			name:     "exact limit reached",
			input:    "/msg " + strings.Repeat("a", maxArgsLen-len("/msg \n")) + "\n",
			wantArgs: []string{"/msg", strings.Repeat("a", maxArgsLen-len("/msg \n"))},
			wantErr:  nil,
		},
		{
			name:    "exceeds limit by one",
			input:   "/msg " + strings.Repeat("a", maxArgsLen+1) + "\n",
			wantErr: errLineTooLong,
		},
		{
			name:    "missing trailing new line",
			input:   "/help",
			wantErr: io.EOF,
		},
		{
			name:     "crlf trimmed cleanly",
			input:    "/nickname john\r\n",
			wantArgs: []string{"/nickname", "john"},
			wantErr:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, args, err := readInputLimited(bufio.NewReader(strings.NewReader(tc.input)))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}

			if err == nil && len(args) == 0 {
				t.Fatal("unexpected empty string")
			}

			if len(args) > maxArgsLen {
				t.Fatalf("line length (%v) too long, no error", len(args))
			}

			if !reflect.DeepEqual(args, tc.wantArgs) || len(args) != len(tc.wantArgs) {
				t.Fatalf(
					"got %d args (%v), want %d (%v)", len(args), args, len(tc.wantArgs),
					tc.wantArgs,
				)
			}
		})
	}
}
