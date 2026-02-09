package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterIssueTools registers issue-related tools
func RegisterIssueTools(s *server.MCPServer, client *ForgejoClient) {
	// list_issues
	s.AddTool(
		mcp.NewTool("list_issues",
			mcp.WithDescription("List issues in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("state", mcp.Description("Issue state filter (open, closed, all)")),
			mcp.WithString("labels", mcp.Description("Comma-separated list of label names")),
			mcp.WithString("assignee", mcp.Description("Filter by assignee username")),
			mcp.WithString("milestone", mcp.Description("Filter by milestone name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			state := ""
			labels := ""
			assignee := ""
			milestone := ""
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["state"].(string); ok {
				state = v
			}
			if v, ok := req.Params.Arguments["labels"].(string); ok {
				labels = v
			}
			if v, ok := req.Params.Arguments["assignee"].(string); ok {
				assignee = v
			}
			if v, ok := req.Params.Arguments["milestone"].(string); ok {
				milestone = v
			}
			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			issues, err := client.ListRepoIssues(ctx, owner, repo, state, labels, assignee, milestone, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(issues, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_issue
	s.AddTool(
		mcp.NewTool("get_issue",
			mcp.WithDescription("Get details of a specific issue"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("issue_number", mcp.Required(), mcp.Description("Issue number")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			issueNumber := int64(req.Params.Arguments["issue_number"].(float64))

			issue, err := client.GetIssue(ctx, owner, repo, issueNumber)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(issue, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_issue
	s.AddTool(
		mcp.NewTool("create_issue",
			mcp.WithDescription("Create a new issue in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("title", mcp.Required(), mcp.Description("Issue title")),
			mcp.WithString("body", mcp.Description("Issue body/description")),
			mcp.WithString("assignee", mcp.Description("Username of assignee")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)

			opts := &CreateIssueOption{
				Title: req.Params.Arguments["title"].(string),
			}
			if v, ok := req.Params.Arguments["body"].(string); ok {
				opts.Body = v
			}
			if v, ok := req.Params.Arguments["assignee"].(string); ok {
				opts.Assignee = v
			}

			issue, err := client.CreateIssue(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(issue, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// update_issue
	s.AddTool(
		mcp.NewTool("update_issue",
			mcp.WithDescription("Update an existing issue"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("issue_number", mcp.Required(), mcp.Description("Issue number")),
			mcp.WithString("title", mcp.Description("New issue title")),
			mcp.WithString("body", mcp.Description("New issue body")),
			mcp.WithString("state", mcp.Description("New issue state (open, closed)")),
			mcp.WithString("assignee", mcp.Description("Username of assignee")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			issueNumber := int64(req.Params.Arguments["issue_number"].(float64))

			opts := &EditIssueOption{}
			if v, ok := req.Params.Arguments["title"].(string); ok {
				opts.Title = v
			}
			if v, ok := req.Params.Arguments["body"].(string); ok {
				opts.Body = v
			}
			if v, ok := req.Params.Arguments["state"].(string); ok {
				opts.State = v
			}
			if v, ok := req.Params.Arguments["assignee"].(string); ok {
				opts.Assignee = v
			}

			issue, err := client.UpdateIssue(ctx, owner, repo, issueNumber, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(issue, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_issue_comments
	s.AddTool(
		mcp.NewTool("list_issue_comments",
			mcp.WithDescription("List comments on an issue"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("issue_number", mcp.Required(), mcp.Description("Issue number")),
			mcp.WithString("since", mcp.Description("Show comments updated after this time (ISO 8601)")),
			mcp.WithString("before", mcp.Description("Show comments updated before this time (ISO 8601)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			issueNumber := int64(req.Params.Arguments["issue_number"].(float64))
			since := ""
			before := ""

			if v, ok := req.Params.Arguments["since"].(string); ok {
				since = v
			}
			if v, ok := req.Params.Arguments["before"].(string); ok {
				before = v
			}

			comments, err := client.ListIssueComments(ctx, owner, repo, issueNumber, since, before)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(comments, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_issue_comment
	s.AddTool(
		mcp.NewTool("create_issue_comment",
			mcp.WithDescription("Add a comment to an issue"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithNumber("issue_number", mcp.Required(), mcp.Description("Issue number")),
			mcp.WithString("body", mcp.Required(), mcp.Description("Comment body")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			issueNumber := int64(req.Params.Arguments["issue_number"].(float64))
			body := req.Params.Arguments["body"].(string)

			comment, err := client.CreateIssueComment(ctx, owner, repo, issueNumber, body)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(comment, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
