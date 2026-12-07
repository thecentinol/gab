package main

import (
	"strconv"
	"testing"
)

func TestHistoryEmpty(t *testing.T) {
	var h history

	if got, ok := h.prev("typed"); ok || got != "" {
		t.Fatalf("prev on empty history = (%q, %v), want (\"\", false)", got, ok)
	}

	if h.cursor != 0 {
		t.Fatalf("cursor = %d after prev on empty history, want 0", h.cursor)
	}

	if h.draft != "" {
		t.Fatalf("draft = %q after prev on empty history, want empty", h.draft)
	}

	if got, ok := h.next(); ok || got != "" {
		t.Fatalf("next on empty history = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestHistoryPushResetsCursor(t *testing.T) {
	h := history{entries: []string{"a", "b"}, cursor: 0, draft: "stale"}

	h.push("c")

	if h.cursor != len(h.entries) {
		t.Fatalf("cursor = %d after push, want %d", h.cursor, len(h.entries))
	}

	if h.draft != "" {
		t.Fatalf("draft = %q after push, want empty", h.draft)
	}
}

func TestHistoryPrevNextDraft(t *testing.T) {
	h := history{entries: []string{"a", "b"}, cursor: 2}

	// browsing back saves the in-progress input as the draft
	if got, ok := h.prev("draft"); !ok || got != "b" {
		t.Fatalf("first prev = (%q, %v), want (\"b\", true)", got, ok)
	}

	// subsequent prevs must not overwrite the draft with a recalled entry
	if got, ok := h.prev("draft"); !ok || got != "a" {
		t.Fatalf("second prev = (%q, %v), want (\"a\", true)", got, ok)
	}

	if got, ok := h.next(); !ok || got != "b" {
		t.Fatalf("first next = (%q, %v), want (\"b\", true)", got, ok)
	}

	// stepping past the newest entry restores the draft
	if got, ok := h.next(); !ok || got != "draft" {
		t.Fatalf("second next = (%q, %v), want (\"draft\", true)", got, ok)
	}
}

func TestHistoryPrevStopsAtOldest(t *testing.T) {
	h := history{entries: []string{"a"}, cursor: 1}

	if got, ok := h.prev(""); !ok || got != "a" {
		t.Fatalf("prev = (%q, %v), want (\"a\", true)", got, ok)
	}

	if got, ok := h.prev(""); ok || got != "" {
		t.Fatalf("prev at oldest = (%q, %v), want (\"\", false)", got, ok)
	}

	if h.cursor != 0 {
		t.Fatalf("cursor = %d at oldest, want 0", h.cursor)
	}
}

func TestHistoryNextStopsAtNewest(t *testing.T) {
	h := history{entries: []string{"a"}, cursor: 1}

	if got, ok := h.next(); ok || got != "" {
		t.Fatalf("next at newest = (%q, %v), want (\"\", false)", got, ok)
	}

	if h.cursor != 1 {
		t.Fatalf("cursor = %d at newest, want 1", h.cursor)
	}
}

func TestHistoryPushDedupesConsecutive(t *testing.T) {
	var h history

	h.push("a")
	h.push("a")

	if len(h.entries) != 1 {
		t.Fatalf("entries = %q, want [a]", h.entries)
	}
}

func TestHistoryPushKeepsNonConsecutiveDuplicates(t *testing.T) {
	var h history

	h.push("a")
	h.push("b")
	h.push("a")

	if len(h.entries) != 3 {
		t.Fatalf("entries = %q, want [a b a]", h.entries)
	}
}

// a duplicate that is skipped must still leave the history on a fresh line,
// otherwise a later next() can resurrect the draft from before browsing
func TestHistoryPushDuplicateResetsBrowsingState(t *testing.T) {
	h := history{entries: []string{"a", "b"}, cursor: 2}

	if _, ok := h.prev("draft"); !ok {
		t.Fatal("prev failed")
	}

	h.push("b") // duplicates the last entry

	if h.cursor != len(h.entries) {
		t.Fatalf("cursor = %d after duplicate push, want %d", h.cursor, len(h.entries))
	}

	if h.draft != "" {
		t.Fatalf("draft = %q after duplicate push, want empty", h.draft)
	}

	if got, ok := h.next(); ok || got != "" {
		t.Fatalf("next after duplicate push = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestHistoryPushCapsEntries(t *testing.T) {
	var h history

	for i := 0; i <= maxHistory; i++ {
		h.push(strconv.Itoa(i))
	}

	if len(h.entries) != maxHistory {
		t.Fatalf("len(entries) = %d, want %d", len(h.entries), maxHistory)
	}

	if h.entries[0] != "1" {
		t.Fatalf("entries[0] = %q, want \"1\" (oldest dropped)", h.entries[0])
	}

	if h.entries[len(h.entries)-1] != strconv.Itoa(maxHistory) {
		t.Fatalf("last entry = %q, want %d", h.entries[len(h.entries)-1], maxHistory)
	}

	if h.cursor != len(h.entries) {
		t.Fatalf("cursor = %d, want %d", h.cursor, len(h.entries))
	}
}

func TestHistoryNavigationSequence(t *testing.T) {
	var h history
	h.push("first")
	h.push("second")

	if got, _ := h.prev(""); got != "second" { //nolint:goconst
		t.Fatalf("prev = %q, want \"second\"", got)
	}

	if got, _ := h.prev(""); got != "first" {
		t.Fatalf("prev = %q, want \"first\"", got)
	}

	if got, _ := h.next(); got != "second" {
		t.Fatalf("next = %q, want \"second\"", got)
	}

	// sending from history appends and returns to a fresh line
	h.push("second")
	if h.cursor != len(h.entries) {
		t.Fatalf("cursor = %d after push, want %d", h.cursor, len(h.entries))
	}

	if got, _ := h.prev(""); got != "second" {
		t.Fatalf("prev after push = %q, want \"second\"", got)
	}
}
