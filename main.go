package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/mark3labs/mcp-go/server"
)

func main() {
	url := os.Getenv("FORGEJO_URL")
	token := os.Getenv("FORGEJO_TOKEN")
	mode := os.Getenv("TRANSPORT")

	if url == "" {
		log.Fatal("Error: FORGEJO_URL environment variable is required")
	}

	if token == "" {
		log.Fatal("Error: FORGEJO_TOKEN environment variable is required")
	}

	client := NewForgejoClient(url, token)
	s := server.NewMCPServer("forgejo-mcp", "1.0.0")

	RegisterAllTools(s, client)

	if mode == "http" || mode == "sse" {
		runHTTP(s)
	} else {
		runStdio(s)
	}
}

func runStdio(s *server.MCPServer) {
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Stdio server error: %v", err)
	}
}

func runHTTP(s *server.MCPServer) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","mode":"streamable-http"}`))
	})

	// Create streamable HTTP transport
	httpServer := server.NewStreamableHTTPServer(s)

	// Handle MCP requests
	http.Handle("/mcp", httpServer)

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	log.Printf("Forgejo MCP server running on http://%s", addr)
	log.Printf("  MCP endpoint: /mcp")
	log.Printf("  Health check: /health")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
