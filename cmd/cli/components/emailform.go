package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type EmailForm struct {
	toInput      textinput.Model
	subjectInput textinput.Model
	focusIndex   int
}

func NewEmailForm() EmailForm {
	to := textinput.New()
	to.Placeholder = "recipient@example.com"
	to.Width = 40
	to.Focus()

	subject := textinput.New()
	subject.Placeholder = "New job for you"
	subject.Width = 40

	return EmailForm{
		toInput:      to,
		subjectInput: subject,
		focusIndex:   0,
	}
}

func (f EmailForm) Init() tea.Cmd {
	return textinput.Blink
}

func (f EmailForm) View() string {
	s := "Enter email details:\n\n"
	s += fmt.Sprintf("To: %s\nSubject: %s", f.toInput.View(), f.subjectInput.View())
	return s
}

func (f EmailForm) Update(msg tea.Msg) (Form, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			// Focus on the other tab
			if f.focusIndex == 0 {
				f.focusIndex = 1
				f.toInput.Blur()
				f.subjectInput.Focus()
			} else {
				f.focusIndex = 0
				f.subjectInput.Blur()
				f.toInput.Focus()
			}

		default:
			if f.focusIndex == 0 {
				f.toInput, cmd = f.toInput.Update(msg)
			} else {
				f.subjectInput, cmd = f.subjectInput.Update(msg)
			}
		}
	}

	return f, cmd
}

func (f EmailForm) GetData() map[string]string {
	return map[string]string{
		"to":      f.toInput.Value(),
		"subject": f.subjectInput.Value(),
	}
}

func (f EmailForm) IsComplete() bool {
	return f.toInput.Value() != ""
}
