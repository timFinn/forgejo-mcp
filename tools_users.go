package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterUserTools registers user-related tools
func RegisterUserTools(s *server.MCPServer, client *ForgejoClient) {
	// get_authenticated_user
	s.AddTool(
		mcp.NewTool("get_authenticated_user",
			mcp.WithDescription("Get information about the currently authenticated user"),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			user, err := client.GetAuthenticatedUser(ctx)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(user, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_user
	s.AddTool(
		mcp.NewTool("get_user",
			mcp.WithDescription("Get information about a user by username"),
			mcp.WithString("username", mcp.Required(), mcp.Description("Username to look up")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			username := req.Params.Arguments["username"].(string)

			user, err := client.GetUser(ctx, username)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(user, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_user_repos
	s.AddTool(
		mcp.NewTool("list_user_repos",
			mcp.WithDescription("List a user's repositories"),
			mcp.WithString("username", mcp.Required(), mcp.Description("Username")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			username := req.Params.Arguments["username"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			repos, err := client.ListUserRepos(ctx, username, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repos, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_user_orgs
	s.AddTool(
		mcp.NewTool("list_user_orgs",
			mcp.WithDescription("List organizations a user belongs to"),
			mcp.WithString("username", mcp.Required(), mcp.Description("Username")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			username := req.Params.Arguments["username"].(string)

			orgs, err := client.ListUserOrgs(ctx, username)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(orgs, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
