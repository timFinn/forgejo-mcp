package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterBranchTools registers branch-related tools
func RegisterBranchTools(s *server.MCPServer, client *ForgejoClient) {
	// list_branches
	s.AddTool(
		mcp.NewTool("list_branches",
			mcp.WithDescription("List branches in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			branches, err := client.ListBranches(ctx, owner, repo, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(branches, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_branch
	s.AddTool(
		mcp.NewTool("get_branch",
			mcp.WithDescription("Get details of a specific branch"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("branch", mcp.Required(), mcp.Description("Branch name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			branchName := req.Params.Arguments["branch"].(string)

			branch, err := client.GetBranch(ctx, owner, repo, branchName)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(branch, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_branch
	s.AddTool(
		mcp.NewTool("create_branch",
			mcp.WithDescription("Create a new branch in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("new_branch_name", mcp.Required(), mcp.Description("Name for the new branch")),
			mcp.WithString("old_branch_name", mcp.Description("Source branch name")),
			mcp.WithString("old_ref_name", mcp.Description("Source ref (commit SHA, tag, etc.)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)

			opts := &CreateBranchOption{
				NewBranchName: req.Params.Arguments["new_branch_name"].(string),
			}
			if v, ok := req.Params.Arguments["old_branch_name"].(string); ok {
				opts.OldBranchName = v
			}
			if v, ok := req.Params.Arguments["old_ref_name"].(string); ok {
				opts.OldRefName = v
			}

			branch, err := client.CreateBranch(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(branch, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// delete_branch
	s.AddTool(
		mcp.NewTool("delete_branch",
			mcp.WithDescription("Delete a branch from a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("branch", mcp.Required(), mcp.Description("Branch name to delete")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			branchName := req.Params.Arguments["branch"].(string)

			err := client.DeleteBranch(ctx, owner, repo, branchName)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Branch '%s' deleted successfully from %s/%s", branchName, owner, repo)), nil
		},
	)
}
