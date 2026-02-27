package views

import (
	"agent-terminal/models"
	"agent-terminal/types"
	"fmt"
	"time" // Add this line

	"github.com/charmbracelet/lipgloss"
)

// Renderer handles view rendering
type Renderer struct {
	styles *types.Styles
}

// NewRenderer creates a new view renderer
func NewRenderer() *Renderer {
	return &Renderer{
		styles: types.NewStyles(),
	}
}

// Render displays the current state of the model
func (r *Renderer) Render(m *models.Model) string {
	state := m.GetState()

	statusCard := r.renderStatusCard(state)
	logCard := r.renderLogCard(state)
	footer := r.renderFooter()

	return statusCard + "\n" + logCard + footer
}

// renderStatusCard renders the status section
// renderStatusCard renders the status section
func (r *Renderer) renderStatusCard(state *types.AppModel) string {
	uptime := time.Since(state.StartTime).Round(time.Second)

	return r.styles.Card.Copy().
		BorderForeground(r.styles.BorderColor).
		Render(
			r.styles.Title.Render("AGENT STATUS") + "\n\n" +
				r.styles.Status.Render("● Online") + "\n" +
				fmt.Sprintf("Uptime: %s", uptime),
		)
}

// renderLogCard renders the activity log section
func (r *Renderer) renderLogCard(state *types.AppModel) string {
	logContent := ""
	for _, l := range state.Logs {
		logContent += l + "\n"
	}

	return r.styles.Card.Copy().
		BorderForeground(lipgloss.Color("#5FD7FF")).
		Render(
			r.styles.Title.Render("RECENT ACTIVITY") + "\n\n" +
				logContent,
		)
}

// renderFooter renders the footer section
func (r *Renderer) renderFooter() string {
	return r.styles.Footer.Render("\nPress q to quit")
}

// Helper function to render with default styles (for backward compatibility)
func Render(m *models.Model) string {
	renderer := NewRenderer()
	return renderer.Render(m)
}
