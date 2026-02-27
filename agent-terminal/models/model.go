package models

import (
	"time"

	"agent-terminal/types"
)

// Model handles the application state and business logic
type Model struct {
	state *types.AppModel
}

// New creates a new Model with initial state
func New() *Model {
	return &Model{
		state: &types.AppModel{
			StartTime: time.Now(),
			Logs: []string{
				"✓ Agent connected",
				"✓ SSH session established",
				"✓ Awaiting instructions",
			},
			Width:  0,
			Height: 0,
		},
	}
}

// GetState returns the current application state
func (m *Model) GetState() *types.AppModel {
	return m.state
}

// UpdateState updates the application state
func (m *Model) UpdateState(updater func(*types.AppModel)) {
	updater(m.state)
}

// AddLog adds a new log message
func (m *Model) AddLog(message string) {
	m.state.Logs = append(m.state.Logs, message)
}

// GetUptime returns the current uptime
func (m *Model) GetUptime() time.Duration {
	return time.Since(m.state.StartTime).Round(time.Second)
}

// SetDimensions sets the terminal dimensions
func (m *Model) SetDimensions(width, height int) {
	m.state.Width = width
	m.state.Height = height
}