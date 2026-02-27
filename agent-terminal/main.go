package main

import (
	"log"

	"agent-terminal/server"
	"agent-terminal/types"
)

func main() {
	config := &types.ServerConfig{
		Host:        "localhost",
		Port:        "4279",
		HostKeyPath: ".ssh/id_ed25519",
	}

	srv := server.NewServer(config)

	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
}