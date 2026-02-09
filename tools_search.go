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
			q := req.Params.Arguments["q"].(string)
			var topic, includeDesc, private, archived *bool
			sort := ""
			order := ""
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["topic"].(bool); ok {
				topic = &v
			}
			if v, ok := req.Params.Arguments["includeDesc"].(bool); ok {
				includeDesc = &v
			}
			if v, ok := req.Params.Arguments["private"].(bool); ok {
				private = &v
			}
			if v, ok := req.Params.Arguments["archived"].(bool); ok {
				archived = &v
			}
			if v, ok := req.Params.Arguments["sort"].(string); ok {
				sort = v
			}
			if v, ok := req.Params.Arguments["order"].(string); ok {
				order = v
			}
			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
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
			q := req.Params.Arguments["q"].(string)
			state := ""
			issueType := ""
			labels := ""
			milestones := ""
			owner := ""
			var assigned, created, mentioned, reviewRequested *bool
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["state"].(string); ok {
				state = v
			}
			if v, ok := req.Params.Arguments["type"].(string); ok {
				issueType = v
			}
			if v, ok := req.Params.Arguments["labels"].(string); ok {
				labels = v
			}
			if v, ok := req.Params.Arguments["milestones"].(string); ok {
				milestones = v
			}
			if v, ok := req.Params.Arguments["owner"].(string); ok {
				owner = v
			}
			if v, ok := req.Params.Arguments["assigned"].(bool); ok {
				assigned = &v
			}
			if v, ok := req.Params.Arguments["created"].(bool); ok {
				created = &v
			}
			if v, ok := req.Params.Arguments["mentioned"].(bool); ok {
				mentioned = &v
			}
			if v, ok := req.Params.Arguments["review_requested"].(bool); ok {
				reviewRequested = &v
			}
			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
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
			q := req.Params.Arguments["q"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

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
			q := req.Params.Arguments["q"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			result, err := client.SearchCode(ctx, q, page, limit)
			if err != nil {
				return mcp.NewToolResultText(fmt.Sprintf("Code search failed. This feature may not be enabled on this Forgejo instance. Error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
