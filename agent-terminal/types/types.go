package types

import (
	"time"

	"github.com/charmbracelet/lipgloss"
)

// AppModel defines the core application state structure
type AppModel struct {
	StartTime time.Time
	Logs      []string
	Width     int
	Height    int
}

// LogEntry represents a single log message with metadata
type LogEntry struct {
	Timestamp time.Time
	Message   string
	Level     LogLevel
}

// LogLevel represents the severity of a log message
type LogLevel string

const (
	Info  LogLevel = "INFO"
	Warn  LogLevel = "WARN"
	Error LogLevel = "ERROR"
	Debug LogLevel = "DEBUG"
)

// ServerConfig holds SSH server configuration
type ServerConfig struct {
	Host        string
	Port        string
	HostKeyPath string
}

// Message types for tea.Msg
type (
	// TickMsg is sent on each timer tick
	TickMsg time.Time
	
	// ErrorMsg represents an error that occurred
	ErrorMsg struct {
		Err error
	}
)

// Styles defines the visual styling for the UI
type Styles struct {
	Card        lipgloss.Style
	Title       lipgloss.Style
	Status      lipgloss.Style
	Log         lipgloss.Style
	Footer      lipgloss.Style
	BorderColor lipgloss.AdaptiveColor
}

// NewStyles creates a new Styles instance with defaults
func NewStyles() *Styles {
	return &Styles{
		Card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(1, 2).
			MarginBottom(1),
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF87")),
		Status: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FF00")).
			Bold(true),
		Log: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5FD7FF")),
		Footer: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#888888")),
		BorderColor: lipgloss.AdaptiveColor{Light: "#00FF87", Dark: "#00FF87"},
	}
}