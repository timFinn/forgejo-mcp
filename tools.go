package main

import (
	"github.com/mark3labs/mcp-go/server"
)

// RegisterAllTools registers all Forgejo tools with the MCP server
func RegisterAllTools(s *server.MCPServer, client *ForgejoClient) {
	RegisterRepositoryTools(s, client)
	RegisterIssueTools(s, client)
	RegisterPullRequestTools(s, client)
	RegisterBranchTools(s, client)
	RegisterFileTools(s, client)
	RegisterUserTools(s, client)
	RegisterOrganizationTools(s, client)
	RegisterReleaseTools(s, client)
	RegisterSearchTools(s, client)
}
