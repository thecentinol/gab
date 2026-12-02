package main

import "charm.land/bubbles/v2/key"

type keybinds struct {
	switchFocus,
	sendMsg,
	quit key.Binding
}

var defaultKeybinds = keybinds{
	switchFocus: key.NewBinding(
		key.WithKeys("tab"),
	),

	sendMsg: key.NewBinding(
		key.WithKeys("enter"),
	),

	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
	),
}
