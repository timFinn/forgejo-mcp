import { z } from 'zod';
import { getClient } from '../client.js';

export const pullRequestTools = {
  list_pull_requests: {
    description: 'List pull requests in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      state: z.enum(['open', 'closed', 'all']).optional().describe('PR state filter'),
      sort: z
        .enum(['oldest', 'recentupdate', 'leastupdate', 'mostcomment', 'leastcomment', 'priority'])
        .optional()
        .describe('Sort order'),
      labels: z.string().optional().describe('Comma-separated list of label names'),
      milestone: z.number().optional().describe('Filter by milestone ID'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      state?: 'open' | 'closed' | 'all';
      sort?: 'oldest' | 'recentupdate' | 'leastupdate' | 'mostcomment' | 'leastcomment' | 'priority';
      labels?: string;
      milestone?: number;
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const { owner, repo, ...params } = args;
      const prs = await client.listRepoPullRequests(owner, repo, params);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(prs, null, 2),
          },
        ],
      };
    },
  },

  get_pull_request: {
    description: 'Get details of a specific pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      pull_number: z.number().describe('Pull request number'),
    }),
    handler: async (args: { owner: string; repo: string; pull_number: number }) => {
      const client = getClient();
      const pr = await client.getPullRequest(args.owner, args.repo, args.pull_number);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(pr, null, 2),
          },
        ],
      };
    },
  },

  create_pull_request: {
    description: 'Create a new pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      title: z.string().describe('PR title'),
      body: z.string().optional().describe('PR description'),
      head: z.string().describe('Source branch (or user:branch for cross-repo)'),
      base: z.string().describe('Target branch'),
      assignee: z.string().optional().describe('Username of assignee'),
      assignees: z.array(z.string()).optional().describe('List of assignee usernames'),
      labels: z.array(z.number()).optional().describe('List of label IDs'),
      milestone: z.number().optional().describe('Milestone ID'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      title: string;
      body?: string;
      head: string;
      base: string;
      assignee?: string;
      assignees?: string[];
      labels?: number[];
      milestone?: number;
    }) => {
      const client = getClient();
      const { owner, repo, ...prOptions } = args;
      const pr = await client.createPullRequest(owner, repo, prOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(pr, null, 2),
          },
        ],
      };
    },
  },

  update_pull_request: {
    description: 'Update an existing pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      pull_number: z.number().describe('Pull request number'),
      title: z.string().optional().describe('New PR title'),
      body: z.string().optional().describe('New PR description'),
      state: z.enum(['open', 'closed']).optional().describe('New PR state'),
      base: z.string().optional().describe('New target branch'),
      assignee: z.string().optional().describe('Username of assignee'),
      assignees: z.array(z.string()).optional().describe('List of assignee usernames'),
      labels: z.array(z.number()).optional().describe('List of label IDs'),
      milestone: z.number().optional().describe('Milestone ID'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      pull_number: number;
      title?: string;
      body?: string;
      state?: 'open' | 'closed';
      base?: string;
      assignee?: string;
      assignees?: string[];
      labels?: number[];
      milestone?: number;
    }) => {
      const client = getClient();
      const { owner, repo, pull_number, ...updateOptions } = args;
      const pr = await client.updatePullRequest(owner, repo, pull_number, updateOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(pr, null, 2),
          },
        ],
      };
    },
  },

  merge_pull_request: {
    description: 'Merge a pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      pull_number: z.number().describe('Pull request number'),
      merge_method: z
        .enum(['merge', 'rebase', 'rebase-merge', 'squash', 'manually-merged'])
        .describe('Merge method'),
      merge_title: z.string().optional().describe('Title for the merge commit'),
      merge_message: z.string().optional().describe('Message for the merge commit'),
      delete_branch_after_merge: z
        .boolean()
        .optional()
        .describe('Delete the source branch after merge'),
      force_merge: z.boolean().optional().describe('Force merge even if not mergeable'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      pull_number: number;
      merge_method: 'merge' | 'rebase' | 'rebase-merge' | 'squash' | 'manually-merged';
      merge_title?: string;
      merge_message?: string;
      delete_branch_after_merge?: boolean;
      force_merge?: boolean;
    }) => {
      const client = getClient();
      await client.mergePullRequest(args.owner, args.repo, args.pull_number, {
        do: args.merge_method,
        merge_title_field: args.merge_title,
        merge_message_field: args.merge_message,
        delete_branch_after_merge: args.delete_branch_after_merge,
        force_merge: args.force_merge,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: `Pull request #${args.pull_number} merged successfully`,
          },
        ],
      };
    },
  },

  list_pr_commits: {
    description: 'List commits in a pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      pull_number: z.number().describe('Pull request number'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      pull_number: number;
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const commits = await client.listPullRequestCommits(args.owner, args.repo, args.pull_number, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(commits, null, 2),
          },
        ],
      };
    },
  },

  list_pr_files: {
    description: 'List changed files in a pull request',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      pull_number: z.number().describe('Pull request number'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      pull_number: number;
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const files = await client.listPullRequestFiles(args.owner, args.repo, args.pull_number, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(files, null, 2),
          },
        ],
      };
    },
  },
};
