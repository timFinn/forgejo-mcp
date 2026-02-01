import { z } from 'zod';
import { getClient } from '../client.js';

export const issueTools = {
  list_issues: {
    description: 'List issues in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      state: z.enum(['open', 'closed', 'all']).optional().describe('Issue state filter'),
      labels: z.string().optional().describe('Comma-separated list of label names'),
      assignee: z.string().optional().describe('Filter by assignee username'),
      milestone: z.string().optional().describe('Filter by milestone name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      state?: 'open' | 'closed' | 'all';
      labels?: string;
      assignee?: string;
      milestone?: string;
      page?: number;
      limit?: number;
    }) => {
      const client = getClient();
      const { owner, repo, ...params } = args;
      const issues = await client.listRepoIssues(owner, repo, params);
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

  get_issue: {
    description: 'Get details of a specific issue',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      issue_number: z.number().describe('Issue number'),
    }),
    handler: async (args: { owner: string; repo: string; issue_number: number }) => {
      const client = getClient();
      const issue = await client.getIssue(args.owner, args.repo, args.issue_number);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(issue, null, 2),
          },
        ],
      };
    },
  },

  create_issue: {
    description: 'Create a new issue in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      title: z.string().describe('Issue title'),
      body: z.string().optional().describe('Issue body/description'),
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
      assignee?: string;
      assignees?: string[];
      labels?: number[];
      milestone?: number;
    }) => {
      const client = getClient();
      const { owner, repo, ...issueOptions } = args;
      const issue = await client.createIssue(owner, repo, issueOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(issue, null, 2),
          },
        ],
      };
    },
  },

  update_issue: {
    description: 'Update an existing issue',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      issue_number: z.number().describe('Issue number'),
      title: z.string().optional().describe('New issue title'),
      body: z.string().optional().describe('New issue body'),
      state: z.enum(['open', 'closed']).optional().describe('New issue state'),
      assignee: z.string().optional().describe('Username of assignee'),
      assignees: z.array(z.string()).optional().describe('List of assignee usernames'),
      labels: z.array(z.number()).optional().describe('List of label IDs'),
      milestone: z.number().optional().describe('Milestone ID'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      issue_number: number;
      title?: string;
      body?: string;
      state?: 'open' | 'closed';
      assignee?: string;
      assignees?: string[];
      labels?: number[];
      milestone?: number;
    }) => {
      const client = getClient();
      const { owner, repo, issue_number, ...updateOptions } = args;
      const issue = await client.updateIssue(owner, repo, issue_number, updateOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(issue, null, 2),
          },
        ],
      };
    },
  },

  list_issue_comments: {
    description: 'List comments on an issue',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      issue_number: z.number().describe('Issue number'),
      since: z.string().optional().describe('Show comments updated after this time (ISO 8601)'),
      before: z.string().optional().describe('Show comments updated before this time (ISO 8601)'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      issue_number: number;
      since?: string;
      before?: string;
    }) => {
      const client = getClient();
      const comments = await client.listIssueComments(args.owner, args.repo, args.issue_number, {
        since: args.since,
        before: args.before,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(comments, null, 2),
          },
        ],
      };
    },
  },

  create_issue_comment: {
    description: 'Add a comment to an issue',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      issue_number: z.number().describe('Issue number'),
      body: z.string().describe('Comment body'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      issue_number: number;
      body: string;
    }) => {
      const client = getClient();
      const comment = await client.createIssueComment(
        args.owner,
        args.repo,
        args.issue_number,
        args.body
      );
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(comment, null, 2),
          },
        ],
      };
    },
  },
};
