import { z } from 'zod';
import { getClient } from '../client.js';

export const searchTools = {
  search_repositories: {
    description: 'Search for repositories',
    inputSchema: z.object({
      q: z.string().describe('Search query'),
      topic: z.boolean().optional().describe('Search in topics'),
      includeDesc: z.boolean().optional().describe('Include description in search'),
      private: z.boolean().optional().describe('Include private repositories'),
      archived: z.boolean().optional().describe('Include archived repositories'),
      sort: z.string().optional().describe('Sort field (e.g., updated, created, size, stars)'),
      order: z.enum(['asc', 'desc']).optional().describe('Sort order'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      q: string;
      topic?: boolean;
      includeDesc?: boolean;
      private?: boolean;
      archived?: boolean;
      sort?: string;
      order?: 'asc' | 'desc';
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const result = await client.searchRepos(args);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(result, null, 2),
          },
        ],
      };
    },
  },

  search_issues: {
    description: 'Search for issues and pull requests',
    inputSchema: z.object({
      q: z.string().describe('Search query'),
      state: z.enum(['open', 'closed', 'all']).optional().describe('Issue state'),
      type: z.enum(['issues', 'pulls']).optional().describe('Type to search'),
      labels: z.string().optional().describe('Comma-separated label names'),
      milestones: z.string().optional().describe('Comma-separated milestone names'),
      owner: z.string().optional().describe('Repository owner to filter by'),
      assigned: z.boolean().optional().describe('Filter by assigned to authenticated user'),
      created: z.boolean().optional().describe('Filter by created by authenticated user'),
      mentioned: z.boolean().optional().describe('Filter by mentioning authenticated user'),
      review_requested: z.boolean().optional().describe('Filter by review requested from authenticated user'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      q: string;
      state?: 'open' | 'closed' | 'all';
      type?: 'issues' | 'pulls';
      labels?: string;
      milestones?: string;
      owner?: string;
      assigned?: boolean;
      created?: boolean;
      mentioned?: boolean;
      review_requested?: boolean;
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const issues = await client.searchIssues(args);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(issues, null, 2),
          },
        ],
      };
    },
  },

  search_users: {
    description: 'Search for users',
    inputSchema: z.object({
      q: z.string().describe('Search query'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { q: string; page?: number; limit?: number }) => {
      const client = getClient();
      const result = await client.searchUsers(args);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(result, null, 2),
          },
        ],
      };
    },
  },

  search_code: {
    description: 'Search for code (requires code indexer to be enabled on the Forgejo instance)',
    inputSchema: z.object({
      q: z.string().describe('Search query'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { q: string; page?: number; limit?: number }) => {
      const client = getClient();
      try {
        const result = await client.searchCode(args);
        return {
          content: [
            {
              type: 'text' as const,
              text: JSON.stringify(result, null, 2),
            },
          ],
        };
      } catch (error) {
        return {
          content: [
            {
              type: 'text' as const,
              text: `Code search failed. This feature may not be enabled on this Forgejo instance. Error: ${error instanceof Error ? error.message : String(error)}`,
            },
          ],
        };
      }
    },
  },
};
