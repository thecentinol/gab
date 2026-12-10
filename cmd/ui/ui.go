package main

import (
	"image/color"
	"strings"

	"github.com/thecentinol/gab/internal/protocol"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var inputStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder())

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
	client *client

	width  int
	height int

	focus    focus
	keybinds keybinds
	help     help.Model

	viewport viewport.Model
	input    textinput.Model

	lines   []string
	history history
}

func newModel(c *client, keys keybinds) model {
	inpt := textinput.New()
	inpt.Placeholder = "/ for commands, Enter to send"

	style := inpt.Styles()
	style.Cursor.Blink = true

	inpt.SetStyles(style)
	inpt.Focus()

	vp := viewport.New()
	vp.SoftWrap = true

	return model{
		client:   c,
		focus:    focusInput,
		keybinds: keys,
		help:     help.New(),
		viewport: vp,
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

	case serverMsg:
		var line string

		switch msg.kind {
		case SERVER_MSG_STATE:
			m.client.nickname, m.client.room = msg.nick, msg.room
			return m, nil
		case SERVER_MSG_NOTIFICATION:
			line = msg.text
		case SERVER_MSG_ERR:
			line = msg.text
		case SERVER_MSG_DISCONNECT:
			return m.appendLine(msg.text), tea.Quit
		default:
			line = msg.text
		}

		return m.appendLine(line), nil
	}

	switch m.focus {
	case focusInput:
		m.input, cmd = m.input.Update(msg)
		cmds = append(cmds, cmd)
	case focusChat:
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m model) View() tea.View {
	var inBorder color.Color = color.White
	if m.focus == focusInput {
		inBorder = lipgloss.Magenta
	}

	input := inputStyle.
		BorderForeground(inBorder).
		Render(m.input.View())

	var view tea.View
	view.SetContent(lipgloss.JoinVertical(lipgloss.Top, m.viewport.View(), input, m.helpView()))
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
	case key.Matches(msg, m.keybinds.sendMsg) && m.focus == focusInput:
		m.sendMsg(m.input.Value())

	case key.Matches(msg, m.keybinds.historyPrev) && m.focus == focusInput:
		input, ok := m.history.prev(m.input.Value())
		if ok {
			m.input.SetValue(input)
			m.input.CursorEnd()
		}

	case key.Matches(msg, m.keybinds.historyNext) && m.focus == focusInput:
		input, ok := m.history.next()
		if ok {
			m.input.SetValue(input)
			m.input.CursorEnd()
		}

	case key.Matches(msg, m.keybinds.switchFocus):
		m.focus = m.focus.next()
		return m.syncFocus()

	case key.Matches(msg, m.keybinds.scrollUp) && m.focus == focusChat:
		m.viewport.ScrollUp(3)

	case key.Matches(msg, m.keybinds.scrollDown) && m.focus == focusChat:
		m.viewport.ScrollDown(3)

	case key.Matches(msg, m.keybinds.quit):
		return tea.Quit
	}

	return cmd
}

func (m *model) setDimensions(width, height int) {
	m.width, m.height = width, height

	inFrameW, inFrameH := inputStyle.GetFrameSize()

	inputH := 1 + inFrameH

	m.input.SetWidth(max(width-inFrameW-lipgloss.Width(m.input.Prompt)-1, 1))

	m.viewport.SetWidth(max(width, 1))
	m.viewport.SetHeight(max(height-inputH-1, 1)) // the extra -1 is for the helpView()
}

func (m model) helpView() string {
	help := make([]key.Binding, 0, 3)
	render := m.help

	help = append(
		help,
		m.keybinds.switchFocus,
		key.NewBinding(
			key.WithKeys(""),
			key.WithHelp("/help", "all commands"),
		),
		m.keybinds.quit,
	)

	render.Styles.ShortKey = lipgloss.NewStyle().
		Foreground(lipgloss.White)

	render.Styles.ShortDesc = lipgloss.NewStyle().
		Foreground(lipgloss.Magenta)

	render.Styles.ShortSeparator = lipgloss.NewStyle().
		Foreground(lipgloss.White)

	keys := render.ShortHelpView(help)
	nickVal := lipgloss.NewStyle().
		Foreground(lipgloss.Magenta).
		Render(m.client.nickname)
	roomVal := lipgloss.NewStyle().
		Foreground(lipgloss.Magenta).
		Render(m.client.room)

	nick := "nick: " + nickVal
	room := "room: " + roomVal

	if m.client.room == "" {
		return strings.Join([]string{nick, keys}, " ")
	}
	return strings.Join([]string{room, nick, keys}, " ")
}

func (m *model) appendLine(line string) model {
	atBottom := m.viewport.AtBottom()
	m.lines = append(m.lines, line)
	m.viewport.SetContentLines(m.lines)

	if atBottom {
		m.viewport.GotoBottom()
	}

	return *m
}

func (m *model) sendMsg(msg string) {
	cmd, args, ok := protocol.ParseInput(msg)
	if !ok {
		// no need to display error for nil inputs, just ignore
		return
	}

	if err := m.client.sendMsg(msg); err != nil {
		m.appendLine(err.Error())
		return
	}

	m.history.push(m.input.Value())
	m.input.Reset()
	switch cmd {
	case "/msg":
		if m.client.room != "" {
			m.appendLine("you: " + strings.Join(args[1:], " "))
		}
	case "/dm":
		if m.client.room != "" {
			m.appendLine("you [dm]: " + strings.Join(args[2:], " "))
		}
	case "/leave":
		if m.client.room != "" {
			m.appendLine("you left " + m.client.room)
		}
	}
}
