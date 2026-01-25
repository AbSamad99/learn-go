package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type ProcessForm struct {
	recordsInput textinput.Model
}

func NewProcessForm() ProcessForm {
	ri := textinput.New()
	ri.Placeholder = "1000"
	ri.Width = 40
	ri.Focus()

	return ProcessForm{
		recordsInput: ri,
	}
}

func (f ProcessForm) Init() tea.Cmd {
	return textinput.Blink
}

func (f ProcessForm) View() string {
	s := "Enter process details:\n\n"
	s += fmt.Sprintf("Number of Records: %s", f.recordsInput.View())
	return s
}

func (f ProcessForm) Update(msg tea.Msg) (Form, tea.Cmd) {
	var cmd tea.Cmd
	f.recordsInput, cmd = f.recordsInput.Update(msg)
	return f, cmd
}

func (f ProcessForm) GetData() map[string]string {
	return map[string]string{
		"records": f.recordsInput.Value(),
	}
}

func (f ProcessForm) IsComplete() bool {
	return f.recordsInput.Value() != ""
}
