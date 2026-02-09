package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterPullRequestTools registers pull request-related tools
func RegisterPullRequestTools(s *server.MCPServer, client *ForgejoClient) {
	// list_pull_requests
	s.AddTool(
		mcp.NewTool("list_pull_requests",
			mcp.WithDescription("List pull requests in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("state", mcp.Description("PR state filter (open, closed, all)")),
			mcp.WithString("sort", mcp.Description("Sort order (oldest, recentupdate, leastupdate, mostcomment, leastcomment, priority)")),
			mcp.WithString("labels", mcp.Description("Comma-separated list of label names")),
			mcp.WithNumber("milestone", mcp.Description("Filter by milestone ID")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			state := ""
			sort := ""
			labels := ""
			var milestone int64
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["state"].(string); ok {
				state = v
			}
			if v, ok := req.Params.Arguments["sort"].(string); ok {
				sort = v
			}
			if v, ok := req.Params.Arguments["labels"].(string); ok {
				labels = v
			}
			if v, ok := req.Params.Arguments["milestone"].(float64); ok {
				milestone = int64(v)
			}
			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			prs, err := client.ListRepoPullRequests(ctx, owner, repo, state, sort, labels, milestone, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(prs, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_pull_request
	s.AddTool(
		mcp.NewTool("get_pull_request",
			mcp.WithDescription("Get details of a specific pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("pull_number", mcp.Required(), mcp.Description("Pull request number")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			pullNumber := int64(req.Params.Arguments["pull_number"].(float64))

			pr, err := client.GetPullRequest(ctx, owner, repo, pullNumber)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(pr, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_pull_request
	s.AddTool(
		mcp.NewTool("create_pull_request",
			mcp.WithDescription("Create a new pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("title", mcp.Required(), mcp.Description("PR title")),
			mcp.WithString("body", mcp.Description("PR description")),
			mcp.WithString("head", mcp.Required(), mcp.Description("Source branch (or user:branch for cross-repo)")),
			mcp.WithString("base", mcp.Required(), mcp.Description("Target branch")),
			mcp.WithString("assignee", mcp.Description("Username of assignee")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)

			opts := &CreatePullRequestOption{
				Title: req.Params.Arguments["title"].(string),
				Head:  req.Params.Arguments["head"].(string),
				Base:  req.Params.Arguments["base"].(string),
			}
			if v, ok := req.Params.Arguments["body"].(string); ok {
				opts.Body = v
			}
			if v, ok := req.Params.Arguments["assignee"].(string); ok {
				opts.Assignee = v
			}

			pr, err := client.CreatePullRequest(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(pr, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// update_pull_request
	s.AddTool(
		mcp.NewTool("update_pull_request",
			mcp.WithDescription("Update an existing pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("pull_number", mcp.Required(), mcp.Description("Pull request number")),
			mcp.WithString("title", mcp.Description("New PR title")),
			mcp.WithString("body", mcp.Description("New PR description")),
			mcp.WithString("state", mcp.Description("New PR state (open, closed)")),
			mcp.WithString("base", mcp.Description("New target branch")),
			mcp.WithString("assignee", mcp.Description("Username of assignee")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			pullNumber := int64(req.Params.Arguments["pull_number"].(float64))

			opts := &EditPullRequestOption{}
			if v, ok := req.Params.Arguments["title"].(string); ok {
				opts.Title = v
			}
			if v, ok := req.Params.Arguments["body"].(string); ok {
				opts.Body = v
			}
			if v, ok := req.Params.Arguments["state"].(string); ok {
				opts.State = v
			}
			if v, ok := req.Params.Arguments["base"].(string); ok {
				opts.Base = v
			}
			if v, ok := req.Params.Arguments["assignee"].(string); ok {
				opts.Assignee = v
			}

			pr, err := client.UpdatePullRequest(ctx, owner, repo, pullNumber, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(pr, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// merge_pull_request
	s.AddTool(
		mcp.NewTool("merge_pull_request",
			mcp.WithDescription("Merge a pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("pull_number", mcp.Required(), mcp.Description("Pull request number")),
			mcp.WithString("merge_method", mcp.Required(), mcp.Description("Merge method (merge, rebase, rebase-merge, squash, manually-merged)")),
			mcp.WithString("merge_title", mcp.Description("Title for the merge commit")),
			mcp.WithString("merge_message", mcp.Description("Message for the merge commit")),
			mcp.WithBoolean("delete_branch_after_merge", mcp.Description("Delete the source branch after merge")),
			mcp.WithBoolean("force_merge", mcp.Description("Force merge even if not mergeable")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			pullNumber := int64(req.Params.Arguments["pull_number"].(float64))
			mergeMethod := req.Params.Arguments["merge_method"].(string)

			opts := &MergePullRequestOption{
				Do: mergeMethod,
			}
			if v, ok := req.Params.Arguments["merge_title"].(string); ok {
				opts.MergeTitleField = v
			}
			if v, ok := req.Params.Arguments["merge_message"].(string); ok {
				opts.MergeMessageField = v
			}
			if v, ok := req.Params.Arguments["delete_branch_after_merge"].(bool); ok {
				opts.DeleteBranchAfterMerge = v
			}
			if v, ok := req.Params.Arguments["force_merge"].(bool); ok {
				opts.ForceMerge = v
			}

			err := client.MergePullRequest(ctx, owner, repo, pullNumber, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Pull request #%d merged successfully", pullNumber)), nil
		},
	)

	// list_pr_commits
	s.AddTool(
		mcp.NewTool("list_pr_commits",
			mcp.WithDescription("List commits in a pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("pull_number", mcp.Required(), mcp.Description("Pull request number")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			pullNumber := int64(req.Params.Arguments["pull_number"].(float64))
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			commits, err := client.ListPullRequestCommits(ctx, owner, repo, pullNumber, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(commits, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_pr_files
	s.AddTool(
		mcp.NewTool("list_pr_files",
			mcp.WithDescription("List changed files in a pull request"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("pull_number", mcp.Required(), mcp.Description("Pull request number")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			pullNumber := int64(req.Params.Arguments["pull_number"].(float64))
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			files, err := client.ListPullRequestFiles(ctx, owner, repo, pullNumber, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(files, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
