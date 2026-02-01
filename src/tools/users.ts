import { z } from 'zod';
import { getClient } from '../client.js';

export const userTools = {
  get_authenticated_user: {
    description: 'Get information about the currently authenticated user',
    inputSchema: z.object({}),
    handler: async () => {
      const client = getClient();
      const user = await client.getAuthenticatedUser();
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(user, null, 2),
          },
        ],
      };
    },
  },

  get_user: {
    description: 'Get information about a user by username',
    inputSchema: z.object({
      username: z.string().describe('Username to look up'),
    }),
    handler: async (args: { username: string }) => {
      const client = getClient();
      const user = await client.getUser(args.username);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(user, null, 2),
          },
        ],
      };
    },
  },

  list_user_repos: {
    description: "List a user's repositories",
    inputSchema: z.object({
      username: z.string().describe('Username'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { username: string; page?: number; limit?: number }) => {
      const client = getClient();
      const repos = await client.listUserRepos(args.username, {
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

  list_user_orgs: {
    description: "List organizations a user belongs to",
    inputSchema: z.object({
      username: z.string().describe('Username'),
    }),
    handler: async (args: { username: string }) => {
      const client = getClient();
      const orgs = await client.listUserOrgs(args.username);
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
};
