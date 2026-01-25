package components

import tea "github.com/charmbracelet/bubbletea"

// This is the form interface which will be satisfied with the email, report and process forms.
type Form interface {
	Init() tea.Cmd                      // Usually just returns nil, but in the case of form, we'll return a blinking cursor
	View() string                       // Returns the view which will be displayed. As we are dealing with TUI, this will just be a simple string
	Update(msg tea.Msg) (Form, tea.Cmd) // This updates the state of the form based on the input provided by the user
	GetData() map[string]string         // This gets the form as a string map
	IsComplete() bool                   // Used to check if the form is completed or not
}
