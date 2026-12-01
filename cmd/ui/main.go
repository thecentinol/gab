package main

import (
	"log"

	tea "charm.land/bubbletea/v2"
)

func main() {
	m := new(defaultKeybinds)

	_, err := tea.NewProgram(m).Run()
	if err != nil {
		log.Fatal(err)
	}
}
