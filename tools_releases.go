package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterReleaseTools registers release-related tools
func RegisterReleaseTools(s *server.MCPServer, client *ForgejoClient) {
	// list_releases
	s.AddTool(
		mcp.NewTool("list_releases",
			mcp.WithDescription("List releases in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
			mcp.WithBoolean("draft", mcp.Description("Filter by draft status")),
			mcp.WithBoolean("prerelease", mcp.Description("Filter by prerelease status")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			// Handle optional boolean filters
			var draft, prerelease *bool
			args := req.GetArguments()
			if _, ok := args["draft"]; ok {
				v := req.GetBool("draft", false)
				draft = &v
			}
			if _, ok := args["prerelease"]; ok {
				v := req.GetBool("prerelease", false)
				prerelease = &v
			}

			releases, err := client.ListReleases(ctx, owner, repo, page, limit, draft, prerelease)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(releases, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_release
	s.AddTool(
		mcp.NewTool("get_release",
			mcp.WithDescription("Get details of a specific release by ID"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("release_id", mcp.Required(), mcp.Description("Release ID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			releaseID := int64(req.GetInt("release_id", 0))

			release, err := client.GetRelease(ctx, owner, repo, releaseID)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(release, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_release_by_tag
	s.AddTool(
		mcp.NewTool("get_release_by_tag",
			mcp.WithDescription("Get details of a release by tag name"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("tag", mcp.Required(), mcp.Description("Tag name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			tag := req.GetString("tag", "")

			release, err := client.GetReleaseByTag(ctx, owner, repo, tag)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(release, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_release
	s.AddTool(
		mcp.NewTool("create_release",
			mcp.WithDescription("Create a new release"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("tag_name", mcp.Required(), mcp.Description("Tag name for the release")),
			mcp.WithString("target_commitish", mcp.Description("Branch or commit SHA to tag (defaults to default branch)")),
			mcp.WithString("name", mcp.Description("Release name/title")),
			mcp.WithString("body", mcp.Description("Release notes/description")),
			mcp.WithBoolean("draft", mcp.Description("Whether this is a draft release")),
			mcp.WithBoolean("prerelease", mcp.Description("Whether this is a prerelease")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			opts := &CreateReleaseOption{
				TagName:         req.GetString("tag_name", ""),
				TargetCommitish: req.GetString("target_commitish", ""),
				Name:            req.GetString("name", ""),
				Body:            req.GetString("body", ""),
				Draft:           req.GetBool("draft", false),
				Prerelease:      req.GetBool("prerelease", false),
			}

			release, err := client.CreateRelease(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(release, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
