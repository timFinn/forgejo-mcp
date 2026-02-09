package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterRepositoryTools registers repository-related tools
func RegisterRepositoryTools(s *server.MCPServer, client *ForgejoClient) {
	// list_repositories
	s.AddTool(
		mcp.NewTool("list_repositories",
			mcp.WithDescription("List repositories for the authenticated user"),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			repos, err := client.ListMyRepos(ctx, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repos, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_repository
	s.AddTool(
		mcp.NewTool("get_repository",
			mcp.WithDescription("Get details of a specific repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			repository, err := client.GetRepo(ctx, owner, repo)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repository, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_repository
	s.AddTool(
		mcp.NewTool("create_repository",
			mcp.WithDescription("Create a new repository for the authenticated user"),
			mcp.WithString("name", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("description", mcp.Description("Repository description")),
			mcp.WithBoolean("private", mcp.Description("Whether the repository is private")),
			mcp.WithBoolean("auto_init", mcp.Description("Initialize with README")),
			mcp.WithString("default_branch", mcp.Description("Default branch name")),
			mcp.WithString("gitignores", mcp.Description("Gitignore templates (comma-separated)")),
			mcp.WithString("license", mcp.Description("License template")),
			mcp.WithString("readme", mcp.Description("Readme template")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			opts := &CreateRepoOption{
				Name:          req.GetString("name", ""),
				Description:   req.GetString("description", ""),
				Private:       req.GetBool("private", false),
				AutoInit:      req.GetBool("auto_init", false),
				DefaultBranch: req.GetString("default_branch", ""),
				Gitignores:    req.GetString("gitignores", ""),
				License:       req.GetString("license", ""),
				Readme:        req.GetString("readme", ""),
			}

			repository, err := client.CreateRepo(ctx, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repository, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_org_repository
	s.AddTool(
		mcp.NewTool("create_org_repository",
			mcp.WithDescription("Create a new repository in an organization"),
			mcp.WithString("org", mcp.Required(), mcp.Description("Organization name")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("description", mcp.Description("Repository description")),
			mcp.WithBoolean("private", mcp.Description("Whether the repository is private")),
			mcp.WithBoolean("auto_init", mcp.Description("Initialize with README")),
			mcp.WithString("default_branch", mcp.Description("Default branch name")),
			mcp.WithString("gitignores", mcp.Description("Gitignore templates (comma-separated)")),
			mcp.WithString("license", mcp.Description("License template")),
			mcp.WithString("readme", mcp.Description("Readme template")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			org := req.GetString("org", "")
			opts := &CreateRepoOption{
				Name:          req.GetString("name", ""),
				Description:   req.GetString("description", ""),
				Private:       req.GetBool("private", false),
				AutoInit:      req.GetBool("auto_init", false),
				DefaultBranch: req.GetString("default_branch", ""),
				Gitignores:    req.GetString("gitignores", ""),
				License:       req.GetString("license", ""),
				Readme:        req.GetString("readme", ""),
			}

			repository, err := client.CreateOrgRepo(ctx, org, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repository, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// delete_repository
	s.AddTool(
		mcp.NewTool("delete_repository",
			mcp.WithDescription("Delete a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			err := client.DeleteRepo(ctx, owner, repo)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Repository %s/%s deleted successfully", owner, repo)), nil
		},
	)

	// fork_repository
	s.AddTool(
		mcp.NewTool("fork_repository",
			mcp.WithDescription("Fork a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("name", mcp.Description("Name for the forked repository")),
			mcp.WithString("organization", mcp.Description("Organization to fork to")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			opts := &ForkOption{
				Name:         req.GetString("name", ""),
				Organization: req.GetString("organization", ""),
			}

			forked, err := client.ForkRepo(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(forked, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_forks
	s.AddTool(
		mcp.NewTool("list_forks",
			mcp.WithDescription("List forks of a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			forks, err := client.ListForks(ctx, owner, repo, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(forks, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
