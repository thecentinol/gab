package main

import (
	"errors"
	"log"

	tea "charm.land/bubbletea/v2"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	c, err := connect(":8000")
	if err != nil {
		return err
	}
	defer func() {
		if errClose := c.Close(); errClose != nil {
			err = errors.Join(err, errClose)
		}
	}()

	p := tea.NewProgram(newModel(c, defaultKeybinds))

	go c.listen(p)

	_, err = p.Run()
	return err
}
