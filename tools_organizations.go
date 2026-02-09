package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterOrganizationTools registers organization-related tools
func RegisterOrganizationTools(s *server.MCPServer, client *ForgejoClient) {
	// list_organizations
	s.AddTool(
		mcp.NewTool("list_organizations",
			mcp.WithDescription("List all organizations (may require admin privileges for all orgs)"),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			orgs, err := client.ListOrgs(ctx, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(orgs, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// get_organization
	s.AddTool(
		mcp.NewTool("get_organization",
			mcp.WithDescription("Get details of a specific organization"),
			mcp.WithString("org", mcp.Required(), mcp.Description("Organization name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			orgName := req.Params.Arguments["org"].(string)

			org, err := client.GetOrg(ctx, orgName)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(org, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_org_repos
	s.AddTool(
		mcp.NewTool("list_org_repos",
			mcp.WithDescription("List an organization's repositories"),
			mcp.WithString("org", mcp.Required(), mcp.Description("Organization name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			orgName := req.Params.Arguments["org"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			repos, err := client.ListOrgRepos(ctx, orgName, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(repos, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)

	// list_org_members
	s.AddTool(
		mcp.NewTool("list_org_members",
			mcp.WithDescription("List members of an organization"),
			mcp.WithString("org", mcp.Required(), mcp.Description("Organization name")),
			mcp.WithNumber("page", mcp.Description("Page number (1-based)")),
			mcp.WithNumber("limit", mcp.Description("Number of items per page")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			orgName := req.Params.Arguments["org"].(string)
			page := 0
			limit := 0

			if v, ok := req.Params.Arguments["page"].(float64); ok {
				page = int(v)
			}
			if v, ok := req.Params.Arguments["limit"].(float64); ok {
				limit = int(v)
			}

			members, err := client.ListOrgMembers(ctx, orgName, page, limit)
			if err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Forgejo API error: %v", err)), nil
			}

			data, _ := json.MarshalIndent(members, "", "  ")
			return mcp.NewToolResultText(string(data)), nil
		},
	)
}
