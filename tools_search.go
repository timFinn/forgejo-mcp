package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterSearchTools registers search-related tools
func RegisterSearchTools(s *server.MCPServer, client *ForgejoClient) {
	// search_repositories
	s.AddTool(
		mcp.NewTool("search_repositories",
			mcp.WithDescription("Search for repositories"),
			mcp.WithString("q", mcp.Required(), mcp.Description("Search query")),
			mcp.WithBoolean("topic", mcp.Description("Search in topics")),
			mcp.WithBoolean("includeDesc", mcp.Description("Include description in search")),
			mcp.WithBoolean("private", mcp.Description("Include private repositories")),
			mcp.WithBoolean("archived", mcp.Description("Include archived repositories")),
			mcp.WithString("sort", mcp.Description("Sort field (e.g., updated, created, size, stars)")),
			mcp.WithString("order", mcp.Description("Sort order (asc, desc)")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q := req.GetString("q", "")
			sort := req.GetString("sort", "")
			order := req.GetString("order", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			// Handle optional boolean filters
			var topic, includeDesc, private, archived *bool
			args := req.GetArguments()
			if _, ok := args["topic"]; ok {
				v := req.GetBool("topic", false)
				topic = &v
			}
			if _, ok := args["includeDesc"]; ok {
				v := req.GetBool("includeDesc", false)
				includeDesc = &v
			}
			if _, ok := args["private"]; ok {
				v := req.GetBool("private", false)
				private = &v
			}
			if _, ok := args["archived"]; ok {
				v := req.GetBool("archived", false)
				archived = &v
			}

			result, err := client.SearchRepos(ctx, q, topic, includeDesc, private, archived, sort, order, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// search_issues
	s.AddTool(
		mcp.NewTool("search_issues",
			mcp.WithDescription("Search for issues and pull requests"),
			mcp.WithString("q", mcp.Required(), mcp.Description("Search query")),
			mcp.WithString("state", mcp.Description("Issue state (open, closed, all)")),
			mcp.WithString("type", mcp.Description("Type to search (issues, pulls)")),
			mcp.WithString("labels", mcp.Description("Comma-separated label names")),
			mcp.WithString("milestones", mcp.Description("Comma-separated milestone names")),
			mcp.WithString("owner", mcp.Description("Repository owner to filter by")),
			mcp.WithBoolean("assigned", mcp.Description("Filter by assigned to authenticated user")),
			mcp.WithBoolean("created", mcp.Description("Filter by created by authenticated user")),
			mcp.WithBoolean("mentioned", mcp.Description("Filter by mentioning authenticated user")),
			mcp.WithBoolean("review_requested", mcp.Description("Filter by review requested from authenticated user")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q := req.GetString("q", "")
			state := req.GetString("state", "")
			issueType := req.GetString("type", "")
			labels := req.GetString("labels", "")
			milestones := req.GetString("milestones", "")
			owner := req.GetString("owner", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			// Handle optional boolean filters
			var assigned, created, mentioned, reviewRequested *bool
			args := req.GetArguments()
			if _, ok := args["assigned"]; ok {
				v := req.GetBool("assigned", false)
				assigned = &v
			}
			if _, ok := args["created"]; ok {
				v := req.GetBool("created", false)
				created = &v
			}
			if _, ok := args["mentioned"]; ok {
				v := req.GetBool("mentioned", false)
				mentioned = &v
			}
			if _, ok := args["review_requested"]; ok {
				v := req.GetBool("review_requested", false)
				reviewRequested = &v
			}

			issues, err := client.SearchIssues(ctx, q, state, issueType, labels, milestones, owner, assigned, created, mentioned, reviewRequested, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(issues, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// search_users
	s.AddTool(
		mcp.NewTool("search_users",
			mcp.WithDescription("Search for users"),
			mcp.WithString("q", mcp.Required(), mcp.Description("Search query")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q := req.GetString("q", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			result, err := client.SearchUsers(ctx, q, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// search_code
	s.AddTool(
		mcp.NewTool("search_code",
			mcp.WithDescription("Search for code (requires code indexer to be enabled on the Forgejo instance)"),
			mcp.WithString("q", mcp.Required(), mcp.Description("Search query")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			q := req.GetString("q", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			result, err := client.SearchCode(ctx, q, page, limit)
			if err != nil {
				return mcp.NewToolResultText(fmt.Sprintf("Code search failed. This feature may not be enabled on this Forgejo instance. Error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
