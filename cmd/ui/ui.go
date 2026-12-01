package main

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type focus int

const (
	focusInput focus = iota
	focusChat
)

func (f focus) next() focus {
	if f == focusInput {
		return focusChat
	}

	return focusInput
}

type model struct {
	width  int
	height int

	focus    focus
	keybinds keybinds

	viewport viewport.Model
	input    textinput.Model
}

func new(keys keybinds) model {
	inpt := textinput.New()
	inpt.SetVirtualCursor(true)
	inpt.Focus()

	style := inpt.Styles()
	style.Cursor.Blink = true
	inpt.SetStyles(style)

	return model{
		focus:    focusInput,
		keybinds: keys,
		viewport: viewport.New(),
		input:    inpt,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		cmd = m.handleKeyPressMsg(msg)
		cmds = append(cmds, cmd)

	case tea.WindowSizeMsg:
		m.setDimensions(msg.Width, msg.Height)
	}

	if m.focus == focusInput {
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	var view tea.View

	input := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Magenta).
		Width(m.width).
		Render(m.input.View())

	inputH := lipgloss.Height(input)

	vp := lipgloss.NewStyle().
		Width(m.width).
		Height(max(0, m.height-inputH)).
		Render(m.viewport.View())

	content := lipgloss.JoinVertical(
		lipgloss.Top,
		vp,
		input,
	)

	view.SetContent(content)
	view.AltScreen = true

	return view
}

func (m model) syncFocus() tea.Cmd {
	if m.focus == focusInput {
		return m.input.Focus()
	}

	m.input.Blur()
	return nil
}

func (m *model) handleKeyPressMsg(msg tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd

	switch {
	case key.Matches(msg, m.keybinds.switchFocus):
		m.focus = m.focus.next()
		return m.syncFocus()

	case key.Matches(msg, m.keybinds.quit):
		return tea.Quit
	}

	return cmd
}

func (m *model) setDimensions(width, height int) {
	m.width, m.height = width, height
}
