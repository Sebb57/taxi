package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const inputWidth = 30

var (
	docStyle   = lipgloss.NewStyle().Margin(1, 2)
	inputStyle = lipgloss.NewStyle().Width(inputWidth).PaddingRight(2)
	panelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type model struct {
	textInput textinput.Model
	list      list.Model
	guesses   []string

	panelText string

	width, height int
	leftWidth     int
	topHeight     int
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "ctrl+d", "esc":
			return m, tea.Quit

		case "up", "down", "pgup", "pgdown":
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd

		case "enter":
			if it, ok := m.list.SelectedItem().(item); ok {
				// TODO: compare with the secret animal.
				m.guesses = append(m.guesses, it.title)
				m.textInput.Reset()
				m.list.RemoveItem(m.list.Index())
				m.list.ResetFilter()
			}
			return m, nil
		}

		prev := m.textInput.Value()
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		if v := m.textInput.Value(); v != prev {
			if v == "" {
				m.list.ResetFilter()
			} else {
				m.list.SetFilterText(v)
			}
		}
		return m, cmd

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.width = msg.Width - h
		m.height = msg.Height - v
		m.leftWidth = m.width/2 - inputWidth
		m.topHeight = m.height/2 - (m.height / 4)
		m.list.SetSize(max(m.leftWidth-inputWidth, 0), m.topHeight)
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	listWidth := max(m.leftWidth-inputWidth, 0)

	top := lipgloss.JoinHorizontal(lipgloss.Top,
		inputStyle.Height(m.topHeight).Render(m.textInput.View()),
		lipgloss.NewStyle().Width(listWidth).Height(m.topHeight).Render(m.list.View()),
	)

	panel := panelStyle.Width(m.leftWidth).Height(max(m.height-m.topHeight, 3)).Render(m.panelText)
	left := lipgloss.JoinVertical(lipgloss.Left, top, panel)
	right := panelStyle.Width(m.width - m.leftWidth).Height(lipgloss.Height(left)).Render("Tree")
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	v := tea.NewView(docStyle.Render(body))
	v.AltScreen = true
	return v
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = ""
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(inputWidth - 4)

	items := []list.Item{
		item{title: "toto", desc: "option 1"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
		item{title: "tata", desc: "option 2"},
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Taxi"
	l.SetShowFilter(false)
	l.SetShowHelp(false)
	l.SetShowStatusBar(false)

	return model{list: l, textInput: ti, panelText: "Animal placeholder"}
}

func main() {
	p := tea.NewProgram(initialModel())

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
