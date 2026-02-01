import { z } from 'zod';
import { getClient } from '../client.js';

export const organizationTools = {
  list_organizations: {
    description: 'List all organizations (may require admin privileges for all orgs)',
    inputSchema: z.object({
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { page?: number; limit?: number }) => {
      const client = getClient();
      const orgs = await client.listOrgs(args);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(orgs, null, 2),
          },
        ],
      };
    },
  },

  get_organization: {
    description: 'Get details of a specific organization',
    inputSchema: z.object({
      org: z.string().describe('Organization name'),
    }),
    handler: async (args: { org: string }) => {
      const client = getClient();
      const org = await client.getOrg(args.org);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(org, null, 2),
          },
        ],
      };
    },
  },

  list_org_repos: {
    description: "List an organization's repositories",
    inputSchema: z.object({
      org: z.string().describe('Organization name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { org: string; page?: number; limit?: number }) => {
      const client = getClient();
      const repos = await client.listOrgRepos(args.org, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(repos, null, 2),
          },
        ],
      };
    },
  },

  list_org_members: {
    description: 'List members of an organization',
    inputSchema: z.object({
      org: z.string().describe('Organization name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { org: string; page?: number; limit?: number }) => {
      const client = getClient();
      const members = await client.listOrgMembers(args.org, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(members, null, 2),
          },
        ],
      };
    },
  },
};
