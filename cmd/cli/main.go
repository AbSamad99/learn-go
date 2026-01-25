package main

import (
	"fmt"
	"os"

	"task-queue/cmd/cli/components"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	step     int
	selector components.Selector
	form     components.Form
	formType string
}

func initialModel() model {
	return model{
		step:     0,
		selector: components.NewSelector([]string{"Email", "Report", "Process"}),
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "enter":
			switch m.step {
			case 0:
				m.formType = m.selector.Selected()
				m.step = 1

				switch m.formType {
				case "Email":
					m.form = components.NewEmailForm()
				case "Report":
					m.form = components.NewReportForm()
				case "Process":
					m.form = components.NewProcessForm()
				}

				return m, m.form.Init()
			case 1:
				isComplete := m.form.IsComplete()
				if !isComplete {
					return m, nil
				}
				m.step = 2
				return m, nil

			case 2:
				return m, tea.Quit
			}
		}

		switch m.step {
		case 0:
			var cmd tea.Cmd
			m.selector, cmd = m.selector.Update(msg)
			return m, cmd
		case 1:
			var cmd tea.Cmd
			m.form, cmd = m.form.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m model) View() string {
	switch m.step {
	case 0:
		return m.selector.View()
	case 1:
		return m.form.View()
	case 2:
		s := fmt.Sprintf("Confirm %s task:\n\n", m.formType)
		for k, v := range m.form.GetData() {
			s += fmt.Sprintf("  %s: %s\n", k, v)
		}
		s += "\nPress enter to submit, q to quit"
		return s

	}
	return ""
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
