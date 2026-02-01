import { z } from 'zod';
import { getClient } from '../client.js';

export const branchTools = {
  list_branches: {
    description: 'List branches in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { owner: string; repo: string; page?: number; limit?: number }) => {
      const client = getClient();
      const branches = await client.listBranches(args.owner, args.repo, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(branches, null, 2),
          },
        ],
      };
    },
  },

  get_branch: {
    description: 'Get details of a specific branch',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      branch: z.string().describe('Branch name'),
    }),
    handler: async (args: { owner: string; repo: string; branch: string }) => {
      const client = getClient();
      const branch = await client.getBranch(args.owner, args.repo, args.branch);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(branch, null, 2),
          },
        ],
      };
    },
  },

  create_branch: {
    description: 'Create a new branch in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      new_branch_name: z.string().describe('Name for the new branch'),
      old_branch_name: z.string().optional().describe('Source branch name'),
      old_ref_name: z.string().optional().describe('Source ref (commit SHA, tag, etc.)'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      new_branch_name: string;
      old_branch_name?: string;
      old_ref_name?: string;
    }) => {
      const client = getClient();
      const branch = await client.createBranch(args.owner, args.repo, {
        new_branch_name: args.new_branch_name,
        old_branch_name: args.old_branch_name,
        old_ref_name: args.old_ref_name,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(branch, null, 2),
          },
        ],
      };
    },
  },

  delete_branch: {
    description: 'Delete a branch from a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      branch: z.string().describe('Branch name to delete'),
    }),
    handler: async (args: { owner: string; repo: string; branch: string }) => {
      const client = getClient();
      await client.deleteBranch(args.owner, args.repo, args.branch);
      return {
        content: [
          {
            type: 'text' as const,
            text: `Branch '${args.branch}' deleted successfully from ${args.owner}/${args.repo}`,
          },
        ],
      };
    },
  },
};
