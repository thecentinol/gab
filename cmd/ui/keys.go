package main

import "charm.land/bubbles/v2/key"

type keybinds struct {
	switchFocus,
	quit key.Binding
}

var defaultKeybinds = keybinds{
	switchFocus: key.NewBinding(
		key.WithKeys("tab"),
	),

	quit: key.NewBinding(
		key.WithKeys("ctrl+c"),
	),
}
