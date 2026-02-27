# Agent Terminal

A SSH-based terminal interface for monitoring agent status, built with Go and Charmbracelet libraries.

![Agent Terminal Demo](https://via.placeholder.com/800x400?text=Agent+Terminal+Demo)

## Features

- **SSH Server**: Connect remotely via SSH to access the terminal interface
- **Real-time Updates**: Live status monitoring with automatic updates
- **Beautiful UI**: Styled with Lipgloss for a modern, colorful terminal experience
- **Modular Architecture**: Clean separation of concerns with dedicated packages
- **Activity Logging**: Real-time activity feed showing agent operations
- **Cross-platform**: Works on Windows, macOS, and Linux

## Quick Start

### Prerequisites

- Go 1.21 or higher
- Git

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/agent-terminal.git
cd agent-terminal
```

2. **Install dependencies**
```bash
go mod download
```

3. **Generate SSH host key** (if you don't have one)
```bash
mkdir -p .ssh
ssh-keygen -t ed25519 -f .ssh/id_ed25519 -N ""
```

4. **Run the server**
```bash
go run main.go
```

5. **Connect via SSH** (in another terminal)
```bash
ssh localhost -p 4279
```

## Project Structure

```
agent-terminal/
├── main.go              # Application entry point
├── go.mod               # Go module file
├── go.sum               # Go checksums
├── types/               # Shared type definitions
│   └── types.go         # Core types and styles
├── models/              # Business logic layer
│   └── model.go         # Model state and methods
├── views/               # Presentation layer
│   └── view.go          # UI rendering
├── updates/             # Update handling layer
│   └── update.go        # Message processing
└── server/              # SSH server layer
    └── server.go        # Server configuration
```

## Architecture

The application follows a clean, modular architecture:

- **Types Package**: Centralized type definitions shared across packages
- **Models Package**: Manages application state and business logic
- **Views Package**: Handles UI rendering with Lipgloss styles
- **Updates Package**: Processes messages and updates state
- **Server Package**: Configures and runs the SSH server

## Customization

### Changing Colors

Edit the color codes in `types/types.go`:

```go
Title: lipgloss.NewStyle().
    Bold(true).
    Foreground(lipgloss.Color("#YOUR_COLOR_HERE")),
```

### Adding New Features

1. Add new state in `types/types.go`
2. Add business logic in `models/model.go`
3. Add message handling in `updates/update.go`
4. Add UI rendering in `views/view.go`

## Configuration

Edit the server configuration in `main.go`:

```go
config := &types.ServerConfig{
    Host:        "localhost",        // Change to your host
    Port:        "4279",              // Change to your port
    HostKeyPath: ".ssh/id_ed25519",   // Path to SSH host key
}
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - TUI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Wish](https://github.com/charmbracelet/wish) - SSH framework
- [SSH](https://github.com/charmbracelet/ssh) - SSH server implementation

## Running Tests

```bash
go test ./...
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Charmbracelet](https://charm.sh/) for their terminal libraries
- The Go community for tooling and support

## Troubleshooting

### Common Issues

**"Connection refused" when connecting via SSH**
- Ensure the server is running
- Check that the port (4279) is not blocked
- Verify the host configuration

**"No required module provides package" errors**
- Run `go mod tidy` to download dependencies
- Check your internet connection
- Try setting GOPROXY: `go env -w GOPROXY=https://proxy.golang.org,direct`

**SSH host key issues**
- Generate a new host key: `ssh-keygen -t ed25519 -f .ssh/id_ed25519 -N ""`
- Ensure the path in config matches the key location

## Support

For issues and questions:
- Ask someone else
- Check the [Charmbracelet documentation](https://github.com/charmbracelet)

---

Built with Go and Charmbracelet