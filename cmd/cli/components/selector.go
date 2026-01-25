package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type Selector struct {
	cursor  int
	choices []string
}

func NewSelector(choices []string) Selector {
	return Selector{
		cursor:  0,
		choices: choices,
	}
}

func (s Selector) Init() tea.Cmd {
	return nil
}

func (s Selector) Update(msg tea.Msg) (Selector, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down":
			if s.cursor < len(s.choices)-1 {
				s.cursor++
			}
		}
	}

	return s, nil
}

func (s Selector) View() string {
	str := "Select task type:\n\n"
	for i, choice := range s.choices {
		cursor := " "
		if s.cursor == i {
			cursor = ">"
		}
		str += fmt.Sprintf("%s %s\n", cursor, choice)
	}
	return str
}

func (s Selector) Selected() string {
	return s.choices[s.cursor]
}
