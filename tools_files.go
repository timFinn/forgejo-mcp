package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterFileTools registers file-related tools
func RegisterFileTools(s *server.MCPServer, client *ForgejoClient) {
	// get_file_contents
	s.AddTool(
		mcp.NewTool("get_file_contents",
			mcp.WithDescription("Get the contents of a file from a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path to the file")),
			mcp.WithString("ref", mcp.Description("Branch, tag, or commit SHA (defaults to default branch)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			path := req.Params.Arguments["path"].(string)
			ref := ""

			if v, ok := req.Params.Arguments["ref"].(string); ok {
				ref = v
			}

			content, err := client.GetFileContents(ctx, owner, repo, path, ref)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			// Decode base64 content if present
			var decodedContent string
			if content.Content != "" && content.Encoding == "base64" {
				decoded, err := base64.StdEncoding.DecodeString(content.Content)
				if err == nil {
					decodedContent = string(decoded)
				}
			}

			// Create response with decoded content
			response := struct {
				*FileContent
				DecodedContent string `json:"decoded_content,omitempty"`
			}{
				FileContent:    content,
				DecodedContent: decodedContent,
			}

			data, _ := json.MarshalIndent(response, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_directory_contents
	s.AddTool(
		mcp.NewTool("get_directory_contents",
			mcp.WithDescription("List contents of a directory in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path to the directory (empty string for root)")),
			mcp.WithString("ref", mcp.Description("Branch, tag, or commit SHA (defaults to default branch)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			path := req.Params.Arguments["path"].(string)
			ref := ""

			if v, ok := req.Params.Arguments["ref"].(string); ok {
				ref = v
			}

			contents, err := client.GetDirectoryContents(ctx, owner, repo, path, ref)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(contents, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// create_file
	s.AddTool(
		mcp.NewTool("create_file",
			mcp.WithDescription("Create a new file in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path where to create the file")),
			mcp.WithString("content", mcp.Required(), mcp.Description("File content (will be base64 encoded)")),
			mcp.WithString("message", mcp.Required(), mcp.Description("Commit message")),
			mcp.WithString("branch", mcp.Description("Branch to commit to (defaults to default branch)")),
			mcp.WithString("new_branch", mcp.Description("Create a new branch with this name")),
			mcp.WithString("author_name", mcp.Description("Author name for the commit")),
			mcp.WithString("author_email", mcp.Description("Author email for the commit")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			path := req.Params.Arguments["path"].(string)
			content := req.Params.Arguments["content"].(string)
			message := req.Params.Arguments["message"].(string)

			// Base64 encode the content
			base64Content := base64.StdEncoding.EncodeToString([]byte(content))

			opts := &CreateFileOption{
				Content: base64Content,
				Message: message,
			}
			if v, ok := req.Params.Arguments["branch"].(string); ok {
				opts.Branch = v
			}
			if v, ok := req.Params.Arguments["new_branch"].(string); ok {
				opts.NewBranch = v
			}

			authorName := ""
			authorEmail := ""
			if v, ok := req.Params.Arguments["author_name"].(string); ok {
				authorName = v
			}
			if v, ok := req.Params.Arguments["author_email"].(string); ok {
				authorEmail = v
			}
			if authorName != "" && authorEmail != "" {
				opts.Author = &Identity{
					Name:  authorName,
					Email: authorEmail,
				}
			}

			result, err := client.CreateFile(ctx, owner, repo, path, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// update_file
	s.AddTool(
		mcp.NewTool("update_file",
			mcp.WithDescription("Update an existing file in a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path to the file")),
			mcp.WithString("content", mcp.Required(), mcp.Description("New file content (will be base64 encoded)")),
			mcp.WithString("message", mcp.Required(), mcp.Description("Commit message")),
			mcp.WithString("sha", mcp.Required(), mcp.Description("SHA of the file being replaced (get from get_file_contents)")),
			mcp.WithString("branch", mcp.Description("Branch to commit to (defaults to default branch)")),
			mcp.WithString("new_branch", mcp.Description("Create a new branch with this name")),
			mcp.WithString("author_name", mcp.Description("Author name for the commit")),
			mcp.WithString("author_email", mcp.Description("Author email for the commit")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			path := req.Params.Arguments["path"].(string)
			content := req.Params.Arguments["content"].(string)
			message := req.Params.Arguments["message"].(string)
			sha := req.Params.Arguments["sha"].(string)

			// Base64 encode the content
			base64Content := base64.StdEncoding.EncodeToString([]byte(content))

			opts := &UpdateFileOption{
				Content: base64Content,
				Message: message,
				Sha:     sha,
			}
			if v, ok := req.Params.Arguments["branch"].(string); ok {
				opts.Branch = v
			}
			if v, ok := req.Params.Arguments["new_branch"].(string); ok {
				opts.NewBranch = v
			}

			authorName := ""
			authorEmail := ""
			if v, ok := req.Params.Arguments["author_name"].(string); ok {
				authorName = v
			}
			if v, ok := req.Params.Arguments["author_email"].(string); ok {
				authorEmail = v
			}
			if authorName != "" && authorEmail != "" {
				opts.Author = &Identity{
					Name:  authorName,
					Email: authorEmail,
				}
			}

			result, err := client.UpdateFile(ctx, owner, repo, path, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// delete_file
	s.AddTool(
		mcp.NewTool("delete_file",
			mcp.WithDescription("Delete a file from a repository"),
			mcp.WithString("owner", mcp.Required(), mcp.Description("Repository owner username")),
			mcp.WithString("repo", mcp.Required(), mcp.Description("Repository name")),
			mcp.WithString("path", mcp.Required(), mcp.Description("Path to the file")),
			mcp.WithString("message", mcp.Required(), mcp.Description("Commit message")),
			mcp.WithString("sha", mcp.Required(), mcp.Description("SHA of the file being deleted (get from get_file_contents)")),
			mcp.WithString("branch", mcp.Description("Branch to commit to (defaults to default branch)")),
			mcp.WithString("new_branch", mcp.Description("Create a new branch with this name")),
			mcp.WithString("author_name", mcp.Description("Author name for the commit")),
			mcp.WithString("author_email", mcp.Description("Author email for the commit")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			owner := req.Params.Arguments["owner"].(string)
			repo := req.Params.Arguments["repo"].(string)
			path := req.Params.Arguments["path"].(string)
			message := req.Params.Arguments["message"].(string)
			sha := req.Params.Arguments["sha"].(string)

			opts := &DeleteFileOption{
				Message: message,
				Sha:     sha,
			}
			if v, ok := req.Params.Arguments["branch"].(string); ok {
				opts.Branch = v
			}
			if v, ok := req.Params.Arguments["new_branch"].(string); ok {
				opts.NewBranch = v
			}

			authorName := ""
			authorEmail := ""
			if v, ok := req.Params.Arguments["author_name"].(string); ok {
				authorName = v
			}
			if v, ok := req.Params.Arguments["author_email"].(string); ok {
				authorEmail = v
			}
			if authorName != "" && authorEmail != "" {
				opts.Author = &Identity{
					Name:  authorName,
					Email: authorEmail,
				}
			}

			result, err := client.DeleteFile(ctx, owner, repo, path, opts)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(result, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
