package components

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type ReportForm struct {
	typeInput textinput.Model
}

func NewReportForm() ReportForm {
	ti := textinput.New()
	ti.Placeholder = "monthly_sales"
	ti.Width = 40
	ti.Focus()

	return ReportForm{
		typeInput: ti,
	}
}

func (f ReportForm) Init() tea.Cmd {
	return textinput.Blink
}

func (f ReportForm) View() string {
	s := "Enter report details:\n\n"
	s += fmt.Sprintf("Report Type: %s", f.typeInput.View())
	return s
}

func (f ReportForm) Update(msg tea.Msg) (Form, tea.Cmd) {
	var cmd tea.Cmd
	f.typeInput, cmd = f.typeInput.Update(msg)
	return f, cmd
}

func (f ReportForm) GetData() map[string]string {
	return map[string]string{
		"type": f.typeInput.Value(),
	}
}

func (f ReportForm) IsComplete() bool {
	return f.typeInput.Value() != ""
}
