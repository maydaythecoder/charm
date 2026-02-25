package main

import (
	"fmt"
	"log"
	"net"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/wish"
	wishbubbletea "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
	"github.com/charmbracelet/ssh"
)

const (
	host = "localhost"
	port = "4279"
)

type model struct {
	startTime time.Time
	logs      []string
	width     int
	height    int
}

func initialModel() model {
	return model{
		startTime: time.Now(),
		logs: []string{
			"✓ Agent connected",
			"✓ SSH session established",
			"✓ Awaiting instructions",
		},
	}
}

func (m model) Init() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return t
	})
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}

	case time.Time:
		return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
			return t
		})
	}

	return m, nil
}

func (m model) View() string {

	// Styles
	card := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1, 2).
		MarginBottom(1)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00FF87"))

	statusOnline := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#00FF00")).
		Bold(true)

	uptime := time.Since(m.startTime).Round(time.Second)

	statusCard := card.Copy().
		BorderForeground(lipgloss.Color("#00FF87")).
		Render(
			titleStyle.Render("AGENT STATUS") + "\n\n" +
				statusOnline.Render("● Online") + "\n" +
				fmt.Sprintf("Uptime: %s", uptime),
		)

	logContent := ""
	for _, l := range m.logs {
		logContent += l + "\n"
	}

	logCard := card.Copy().
		BorderForeground(lipgloss.Color("#5FD7FF")).
		Render(
			titleStyle.Render("RECENT ACTIVITY") + "\n\n" +
				logContent,
		)

	footer := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888")).
		Render("\nPress q to quit")

	return statusCard + "\n" + logCard + footer
}

func main() {

	srv, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			logging.Middleware(),
			wishbubbletea.Middleware(func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
				m := initialModel()
				opts := []tea.ProgramOption{
					tea.WithInput(sess),
					tea.WithOutput(sess),
					tea.WithAltScreen(),
				}
				return m, opts
			}),
		),
	)

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting SSH server on", host+":"+port)

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}