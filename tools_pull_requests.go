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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			state := req.GetString("state", "")
			sort := req.GetString("sort", "")
			labels := req.GetString("labels", "")
			milestone := int64(req.GetInt("milestone", 0))
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			pullNumber := int64(req.GetInt("pull_number", 0))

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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			opts := &CreatePullRequestOption{
				Title:    req.GetString("title", ""),
				Body:     req.GetString("body", ""),
				Head:     req.GetString("head", ""),
				Base:     req.GetString("base", ""),
				Assignee: req.GetString("assignee", ""),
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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			pullNumber := int64(req.GetInt("pull_number", 0))

			opts := &EditPullRequestOption{
				Title:    req.GetString("title", ""),
				Body:     req.GetString("body", ""),
				State:    req.GetString("state", ""),
				Base:     req.GetString("base", ""),
				Assignee: req.GetString("assignee", ""),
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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			pullNumber := int64(req.GetInt("pull_number", 0))
			mergeMethod := req.GetString("merge_method", "merge")

			opts := &MergePullRequestOption{
				Do:                     mergeMethod,
				MergeTitleField:        req.GetString("merge_title", ""),
				MergeMessageField:      req.GetString("merge_message", ""),
				DeleteBranchAfterMerge: req.GetBool("delete_branch_after_merge", false),
				ForceMerge:             req.GetBool("force_merge", false),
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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			pullNumber := int64(req.GetInt("pull_number", 0))
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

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
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			pullNumber := int64(req.GetInt("pull_number", 0))
			page := req.GetInt("page", 0)
			limit := req.GetInt("limit", 0)

			files, err := client.ListPullRequestFiles(ctx, owner, repo, pullNumber, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(files, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
