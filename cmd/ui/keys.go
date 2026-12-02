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
	),

	sendMsg: key.NewBinding(
		key.WithKeys("enter"),
	),

	scrollUp: key.NewBinding(
		key.WithKeys("k", "up"),
	),

	scrollDown: key.NewBinding(
		key.WithKeys("j", "down"),
	),

	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
	),
}
