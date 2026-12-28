package main

import (
	"fmt"
	"log"

	"github.com/jorgebaptista/octo-manager/internal/githubapi"
	"github.com/jorgebaptista/octo-manager/internal/server"
)

func main() {
	// Initialize GitHub client
	ghClient, err := githubapi.NewClient()
	if err != nil {
		log.Fatalf("Failed to create GitHub client: %v", err)
	}

	router := server.NewRouter(ghClient)

	// Start server
	port := ":8080"
	fmt.Printf("Server running on port http://localhost%s\n", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
