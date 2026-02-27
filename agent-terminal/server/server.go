package server

import (
	"log"
	"net"
	"agent-terminal/models"
	"agent-terminal/types"
	"agent-terminal/updates"
	"agent-terminal/views"
	
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/ssh"
	wish "github.com/charmbracelet/wish"
	wishbubbletea "github.com/charmbracelet/wish/bubbletea"
	"github.com/charmbracelet/wish/logging"
)

// Server represents an SSH server instance
type Server struct {
	config   *types.ServerConfig
	renderer *views.Renderer
}

// NewServer creates a new server instance
func NewServer(config *types.ServerConfig) *Server {
	return &Server{
		config:   config,
		renderer: views.NewRenderer(),
	}
}

// teaHandler creates a Bubble Tea model for each SSH session
func (s *Server) teaHandler(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	m := models.New()
	
	// Create a wrapper that implements tea.Model
	wrapper := &ModelWrapper{
		model:    m,
		renderer: s.renderer,
	}
	
	opts := []tea.ProgramOption{
		tea.WithInput(sess),
		tea.WithOutput(sess),
		tea.WithAltScreen(),
	}
	return wrapper, opts
}

// ModelWrapper wraps our model to implement tea.Model interface
type ModelWrapper struct {
	model    *models.Model
	renderer *views.Renderer
}

// Init implements tea.Model
func (w *ModelWrapper) Init() tea.Cmd {
	return updates.InitialTick()
}

// Update implements tea.Model
func (w *ModelWrapper) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updatedModel, cmd := updates.HandleUpdate(w.model, msg)
	w.model = updatedModel
	return w, cmd
}

// View implements tea.Model
func (w *ModelWrapper) View() string {
	return w.renderer.Render(w.model)
}

// Start begins the SSH server
func (s *Server) Start() error {
	srv, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(s.config.Host, s.config.Port)),
		wish.WithHostKeyPath(s.config.HostKeyPath),
		wish.WithMiddleware(
			logging.Middleware(),
			wishbubbletea.Middleware(s.teaHandler),
		),
	)

	if err != nil {
		return err
	}

	log.Println("Starting SSH server on", s.config.Host+":"+s.config.Port)

	if err := srv.ListenAndServe(); err != nil {
		return err
	}

	return nil
}