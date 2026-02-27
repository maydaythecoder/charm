package updates

import (
	"time"

	"agent-terminal/models"
	"agent-terminal/types"
	
	tea "github.com/charmbracelet/bubbletea"
)

// HandleUpdate processes messages and updates the model
func HandleUpdate(m *models.Model, msg tea.Msg) (*models.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.SetDimensions(msg.Width, msg.Height)

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case time.Time:
		// Handle periodic tick
		return m, createTick()

	case types.ErrorMsg:
		// Handle errors
		m.AddLog("✗ Error: " + msg.Err.Error())
		return m, nil
	}

	return m, nil
}

// createTick returns a command that sends a tick message every second
func createTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return t
	})
}

// InitialTick returns the initial tick command
func InitialTick() tea.Cmd {
	return createTick()
}