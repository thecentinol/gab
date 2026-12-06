package main

import "charm.land/bubbles/v2/key"

type keybinds struct {
	switchFocus,
	sendMsg,
	scrollUp,
	scrollDown,
	quit key.Binding
}

var defaultKeybinds = keybinds{
	switchFocus: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch focus"),
	),

	sendMsg: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "send"),
	),

	scrollUp: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k/↑", "scroll up"),
	),

	scrollDown: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j/", "scroll down"),
	),

	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
		key.WithHelp("ctrl+c", "quit"),
	),
}
