import { z } from 'zod';
import { getClient } from '../client.js';

export const releaseTools = {
  list_releases: {
    description: 'List releases in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      page: z.number().optional().describe('Page number (1-based)'),
      limit: z.number().optional().describe('Number of items per page'),
      draft: z.boolean().optional().describe('Filter by draft status'),
      prerelease: z.boolean().optional().describe('Filter by prerelease status'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      page?: number;
      limit?: number;
      draft?: boolean;
      prerelease?: boolean;
    }) => {
      const client = getClient();
      const { owner, repo, ...params } = args;
      const releases = await client.listReleases(owner, repo, params);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(releases, null, 2),
          },
        ],
      };
    },
  },

  get_release: {
    description: 'Get details of a specific release by ID',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      release_id: z.number().describe('Release ID'),
    }),
    handler: async (args: { owner: string; repo: string; release_id: number }) => {
      const client = getClient();
      const release = await client.getRelease(args.owner, args.repo, args.release_id);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(release, null, 2),
          },
        ],
      };
    },
  },

  get_release_by_tag: {
    description: 'Get details of a release by tag name',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      tag: z.string().describe('Tag name'),
    }),
    handler: async (args: { owner: string; repo: string; tag: string }) => {
      const client = getClient();
      const release = await client.getReleaseByTag(args.owner, args.repo, args.tag);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(release, null, 2),
          },
        ],
      };
    },
  },

  create_release: {
    description: 'Create a new release',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      tag_name: z.string().describe('Tag name for the release'),
      target_commitish: z.string().optional().describe('Branch or commit SHA to tag (defaults to default branch)'),
      name: z.string().optional().describe('Release name/title'),
      body: z.string().optional().describe('Release notes/description'),
      draft: z.boolean().optional().describe('Whether this is a draft release'),
      prerelease: z.boolean().optional().describe('Whether this is a prerelease'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      tag_name: string;
      target_commitish?: string;
      name?: string;
      body?: string;
      draft?: boolean;
      prerelease?: boolean;
    }) => {
      const client = getClient();
      const { owner, repo, ...releaseOptions } = args;
      const release = await client.createRelease(owner, repo, releaseOptions);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(release, null, 2),
          },
        ],
      };
    },
  },
};
