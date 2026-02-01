import { z } from 'zod';
import { getClient } from '../client.js';

export const repositoryTools = {
  list_repositories: {
    description: 'List repositories for the authenticated user',
    inputSchema: z.object({
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { page?: number; limit?: number }) => {
      const client = getClient();
      const repos = await client.listMyRepos(args);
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

  get_repository: {
    description: 'Get details of a specific repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
    }),
    handler: async (args: { owner: string; repo: string }) => {
      const client = getClient();
      const repo = await client.getRepo(args.owner, args.repo);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(repo, null, 2),
          },
        ],
      };
    },
  },

  create_repository: {
    description: 'Create a new repository for the authenticated user',
    inputSchema: z.object({
      name: z.string().describe('Repository name'),
      description: z.string().optional().describe('Repository description'),
      private: z.boolean().optional().describe('Whether the repository is private'),
      auto_init: z.boolean().optional().describe('Initialize with README'),
      default_branch: z.string().optional().describe('Default branch name'),
      gitignores: z.string().optional().describe('Gitignore templates (comma-separated)'),
      license: z.string().optional().describe('License template'),
      readme: z.string().optional().describe('Readme template'),
    }),
    handler: async (args: {
      name: string;
      description?: string;
      private?: boolean;
      auto_init?: boolean;
      default_branch?: string;
      gitignores?: string;
      license?: string;
      readme?: string;
    }) => {
      const client = getClient();
      const repo = await client.createRepo(args);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(repo, null, 2),
          },
        ],
      };
    },
  },

  create_org_repository: {
    description: 'Create a new repository in an organization',
    inputSchema: z.object({
      org: z.string().describe('Organization name'),
      name: z.string().describe('Repository name'),
      description: z.string().optional().describe('Repository description'),
      private: z.boolean().optional().describe('Whether the repository is private'),
      auto_init: z.boolean().optional().describe('Initialize with README'),
      default_branch: z.string().optional().describe('Default branch name'),
      gitignores: z.string().optional().describe('Gitignore templates (comma-separated)'),
      license: z.string().optional().describe('License template'),
      readme: z.string().optional().describe('Readme template'),
    }),
    handler: async (args: {
      org: string;
      name: string;
      description?: string;
      private?: boolean;
      auto_init?: boolean;
      default_branch?: string;
      gitignores?: string;
      license?: string;
      readme?: string;
    }) => {
      const client = getClient();
      const { org, ...repoOptions } = args;
      const repo = await client.createOrgRepo(org, repoOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(repo, null, 2),
          },
        ],
      };
    },
  },

  delete_repository: {
    description: 'Delete a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
    }),
    handler: async (args: { owner: string; repo: string }) => {
      const client = getClient();
      await client.deleteRepo(args.owner, args.repo);
      return {
        content: [
          {
            type: 'text' as const,
            text: `Repository ${args.owner}/${args.repo} deleted successfully`,
          },
        ],
      };
    },
  },

  fork_repository: {
    description: 'Fork a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      name: z.string().optional().describe('Name for the forked repository'),
      organization: z.string().optional().describe('Organization to fork to'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      name?: string;
      organization?: string;
    }) => {
      const client = getClient();
      const { owner, repo, ...forkOptions } = args;
      const forked = await client.forkRepo(owner, repo, forkOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(forked, null, 2),
          },
        ],
      };
    },
  },

  list_forks: {
    description: 'List forks of a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
    }),
    handler: async (args: { owner: string; repo: string; page?: number; limit?: number }) => {
      const client = getClient();
      const forks = await client.listForks(args.owner, args.repo, {
        page: args.page,
        limit: args.limit,
      });
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(forks, null, 2),
          },
        ],
      };
    },
  },
};
