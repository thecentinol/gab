package main

const maxHistory = 500

type history struct {
	entries []string
	cursor  int
	draft   string
}

func (h *history) prev(current string) (string, bool) {
	if h.cursor == 0 {
		return "", false
	}

	if h.cursor == len(h.entries) {
		h.draft = current
	}

	h.cursor--
	return h.entries[h.cursor], true
}

func (h *history) next() (string, bool) {
	if h.cursor >= len(h.entries) {
		return "", false
	}
	h.cursor++
	if h.cursor == len(h.entries) {
		return h.draft, true
	}
	return h.entries[h.cursor], true
}

func (h *history) push(entry string) {
	if len(h.entries) == 0 || h.entries[len(h.entries)-1] != entry {
		if len(h.entries) >= maxHistory {
			h.entries = h.entries[1:]
		}
		h.entries = append(h.entries, entry)
	}

	h.cursor = len(h.entries)
	h.draft = ""
}
