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
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			page := 0
			limit := 0
			var draft *bool
			var prerelease *bool

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}
			if v, ok := req.Params.Arguments["draft"].(bool); ok {
				draft = &v
			}
			if v, ok := req.Params.Arguments["prerelease"].(bool); ok {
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
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			releaseID := int64(req.Params.Arguments["release_id"].(float64))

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
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			tag := req.Params.Arguments["tag"].(string)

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
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)

			opts := &CreateReleaseOption{
				TagName: req.Params.Arguments["tag_name"].(string),
			}
			if v, ok := req.Params.Arguments["target_commitish"].(string); ok {
				opts.TargetCommitish = v
			}
			if v, ok := req.Params.Arguments["name"].(string); ok {
				opts.Name = v
			}
			if v, ok := req.Params.Arguments["body"].(string); ok {
				opts.Body = v
			}
			if v, ok := req.Params.Arguments["draft"].(bool); ok {
				opts.Draft = v
			}
			if v, ok := req.Params.Arguments["prerelease"].(bool); ok {
				opts.Prerelease = v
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
