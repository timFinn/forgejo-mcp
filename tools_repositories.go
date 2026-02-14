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

	// update_repository
	s.AddTool(
		mcp.NewTool("update_repository",
			mcp.WithDescription("Update repository properties such as description, website, visibility, and merge settings. Only fields that are set will be changed."),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("name", mcp.Description("New repository name")),
			mcp.WithString("description", mcp.Description("Short description of the repository")),
			mcp.WithString("website", mcp.Description("URL with more information about the repository")),
			mcp.WithBoolean("private", mcp.Description("Whether the repository is private")),
			mcp.WithBoolean("template", mcp.Description("Whether the repository is a template")),
			mcp.WithBoolean("has_issues", mcp.Description("Enable or disable issues")),
			mcp.WithBoolean("has_wiki", mcp.Description("Enable or disable wiki")),
			mcp.WithBoolean("has_pull_requests", mcp.Description("Enable or disable pull requests")),
			mcp.WithBoolean("has_projects", mcp.Description("Enable or disable projects")),
			mcp.WithBoolean("has_releases", mcp.Description("Enable or disable releases")),
			mcp.WithBoolean("has_packages", mcp.Description("Enable or disable packages")),
			mcp.WithBoolean("has_actions", mcp.Description("Enable or disable actions")),
			mcp.WithString("default_branch", mcp.Description("Default branch name")),
			mcp.WithBoolean("archived", mcp.Description("Archive or unarchive the repository")),
			mcp.WithString("default_merge_style", mcp.Description("Default merge style (merge, rebase, rebase-merge, squash, fast-forward-only)")),
			mcp.WithBoolean("allow_merge_commits", mcp.Description("Allow merge commits")),
			mcp.WithBoolean("allow_rebase", mcp.Description("Allow rebase merging")),
			mcp.WithBoolean("allow_rebase_explicit", mcp.Description("Allow rebase with merge commit")),
			mcp.WithBoolean("allow_squash_merge", mcp.Description("Allow squash merging")),
			mcp.WithBoolean("allow_fast_forward_only_merge", mcp.Description("Allow fast-forward-only merging")),
			mcp.WithBoolean("ignore_whitespace_conflicts", mcp.Description("Ignore whitespace in conflicts")),
			mcp.WithBoolean("default_delete_branch_after_merge", mcp.Description("Default to deleting branch after merge")),
			mcp.WithString("mirror_interval", mcp.Description("Mirror interval (e.g. '8h30m0s')")),
			mcp.WithBoolean("enable_prune", mcp.Description("Enable prune for mirrors")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			opts := &EditRepoOption{}
			args := req.GetArguments()

			if v, ok := args["name"]; ok {
				s := v.(string)
				opts.Name = &s
			}
			if v, ok := args["description"]; ok {
				s := v.(string)
				opts.Description = &s
			}
			if v, ok := args["website"]; ok {
				s := v.(string)
				opts.Website = &s
			}
			if v, ok := args["private"]; ok {
				b := v.(bool)
				opts.Private = &b
			}
			if v, ok := args["template"]; ok {
				b := v.(bool)
				opts.Template = &b
			}
			if v, ok := args["has_issues"]; ok {
				b := v.(bool)
				opts.HasIssues = &b
			}
			if v, ok := args["has_wiki"]; ok {
				b := v.(bool)
				opts.HasWiki = &b
			}
			if v, ok := args["has_pull_requests"]; ok {
				b := v.(bool)
				opts.HasPullRequests = &b
			}
			if v, ok := args["has_projects"]; ok {
				b := v.(bool)
				opts.HasProjects = &b
			}
			if v, ok := args["has_releases"]; ok {
				b := v.(bool)
				opts.HasReleases = &b
			}
			if v, ok := args["has_packages"]; ok {
				b := v.(bool)
				opts.HasPackages = &b
			}
			if v, ok := args["has_actions"]; ok {
				b := v.(bool)
				opts.HasActions = &b
			}
			if v, ok := args["default_branch"]; ok {
				s := v.(string)
				opts.DefaultBranch = &s
			}
			if v, ok := args["archived"]; ok {
				b := v.(bool)
				opts.Archived = &b
			}
			if v, ok := args["default_merge_style"]; ok {
				s := v.(string)
				opts.DefaultMergeStyle = &s
			}
			if v, ok := args["allow_merge_commits"]; ok {
				b := v.(bool)
				opts.AllowMerge = &b
			}
			if v, ok := args["allow_rebase"]; ok {
				b := v.(bool)
				opts.AllowRebase = &b
			}
			if v, ok := args["allow_rebase_explicit"]; ok {
				b := v.(bool)
				opts.AllowRebaseMerge = &b
			}
			if v, ok := args["allow_squash_merge"]; ok {
				b := v.(bool)
				opts.AllowSquash = &b
			}
			if v, ok := args["allow_fast_forward_only_merge"]; ok {
				b := v.(bool)
				opts.AllowFastForwardOnly = &b
			}
			if v, ok := args["ignore_whitespace_conflicts"]; ok {
				b := v.(bool)
				opts.IgnoreWhitespaceConflicts = &b
			}
			if v, ok := args["default_delete_branch_after_merge"]; ok {
				b := v.(bool)
				opts.DefaultDeleteBranchAfterMerge = &b
			}
			if v, ok := args["mirror_interval"]; ok {
				s := v.(string)
				opts.MirrorInterval = &s
			}
			if v, ok := args["enable_prune"]; ok {
				b := v.(bool)
				opts.EnablePrune = &b
			}

			repository, err := client.UpdateRepo(ctx, owner, repo, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repository, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_repo_topics
	s.AddTool(
		mcp.NewTool("get_repo_topics",
			mcp.WithDescription("List topics of a repository"),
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

			topics, err := client.GetRepoTopics(ctx, owner, repo, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(topics, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// update_repo_topics
	s.AddTool(
		mcp.NewTool("update_repo_topics",
			mcp.WithDescription("Replace all topics of a repository (max 25 topics)"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithArray("topics", mcp.Required(), mcp.Description("Array of topic names to set")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")

			topicsRaw, ok := req.GetArguments()["topics"]
			if !ok {
				return mcp.NewToolResultError("missing required parameter: topics"), nil
			}

			topicsArr, ok := topicsRaw.([]interface{})
			if !ok {
				return mcp.NewToolResultError("topics must be an array of strings"), nil
			}

			topics := make([]string, 0, len(topicsArr))
			for _, t := range topicsArr {
				s, ok := t.(string)
				if !ok {
					return mcp.NewToolResultError("each topic must be a string"), nil
				}
				topics = append(topics, s)
			}

			err := client.UpdateRepoTopics(ctx, owner, repo, &RepoTopicOptions{Topics: topics})
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Topics for %s/%s updated successfully", owner, repo)), nil
		},
	)

	// add_repo_topic
	s.AddTool(
		mcp.NewTool("add_repo_topic",
			mcp.WithDescription("Add a topic to a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("topic", mcp.Required(), mcp.Description("Topic name to add")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			topic := req.GetString("topic", "")

			err := client.AddRepoTopic(ctx, owner, repo, topic)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Topic '%s' added to %s/%s successfully", topic, owner, repo)), nil
		},
	)

	// delete_repo_topic
	s.AddTool(
		mcp.NewTool("delete_repo_topic",
			mcp.WithDescription("Delete a topic from a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("topic", mcp.Required(), mcp.Description("Topic name to remove")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.GetString("owner", "")
			repo := req.GetString("repo", "")
			topic := req.GetString("topic", "")

			err := client.DeleteRepoTopic(ctx, owner, repo, topic)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			return mcp.NewToolResultText(fmt.Sprintf("Topic '%s' removed from %s/%s successfully", topic, owner, repo)), nil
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
