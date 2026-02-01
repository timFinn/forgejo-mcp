import { z } from 'zod';
import { getClient } from '../client.js';

export const fileTools = {
  get_file_contents: {
    description: 'Get the contents of a file from a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      path: z.string().describe('Path to the file'),
      ref: z.string().optional().describe('Branch, tag, or commit SHA (defaults to default branch)'),
    }),
    handler: async (args: { owner: string; repo: string; path: string; ref?: string }) => {
      const client = getClient();
      const content = await client.getFileContents(args.owner, args.repo, args.path, args.ref);

      let decodedContent = '';
      if (content.content && content.encoding === 'base64') {
        decodedContent = Buffer.from(content.content, 'base64').toString('utf-8');
      }

      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(
              {
                ...content,
                decoded_content: decodedContent || undefined,
              },
              null,
              2
            ),
          },
        ],
      };
    },
  },

  get_directory_contents: {
    description: 'List contents of a directory in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      path: z.string().describe('Path to the directory (empty string for root)'),
      ref: z.string().optional().describe('Branch, tag, or commit SHA (defaults to default branch)'),
    }),
    handler: async (args: { owner: string; repo: string; path: string; ref?: string }) => {
      const client = getClient();
      const contents = await client.getDirectoryContents(args.owner, args.repo, args.path, args.ref);
      return {
        content: [
          {
            type: 'text' as const,
            text: JSON.stringify(contents, null, 2),
          },
        ],
      };
    },
  },

  create_file: {
    description: 'Create a new file in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      path: z.string().describe('Path where to create the file'),
      content: z.string().describe('File content (will be base64 encoded)'),
      message: z.string().describe('Commit message'),
      branch: z.string().optional().describe('Branch to commit to (defaults to default branch)'),
      new_branch: z.string().optional().describe('Create a new branch with this name'),
      author_name: z.string().optional().describe('Author name for the commit'),
      author_email: z.string().optional().describe('Author email for the commit'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      path: string;
      content: string;
      message: string;
      branch?: string;
      new_branch?: string;
      author_name?: string;
      author_email?: string;
    }) => {
      const client = getClient();
      const base64Content = Buffer.from(args.content).toString('base64');

      const options: Parameters<typeof client.createFile>[3] = {
        content: base64Content,
        message: args.message,
        branch: args.branch,
        new_branch: args.new_branch,
      };

      if (args.author_name && args.author_email) {
        options.author = {
          name: args.author_name,
          email: args.author_email,
        };
      }

      const result = await client.createFile(args.owner, args.repo, args.path, options);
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

  update_file: {
    description: 'Update an existing file in a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      path: z.string().describe('Path to the file'),
      content: z.string().describe('New file content (will be base64 encoded)'),
      message: z.string().describe('Commit message'),
      sha: z.string().describe('SHA of the file being replaced (get from get_file_contents)'),
      branch: z.string().optional().describe('Branch to commit to (defaults to default branch)'),
      new_branch: z.string().optional().describe('Create a new branch with this name'),
      author_name: z.string().optional().describe('Author name for the commit'),
      author_email: z.string().optional().describe('Author email for the commit'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      path: string;
      content: string;
      message: string;
      sha: string;
      branch?: string;
      new_branch?: string;
      author_name?: string;
      author_email?: string;
    }) => {
      const client = getClient();
      const base64Content = Buffer.from(args.content).toString('base64');

      const options: Parameters<typeof client.updateFile>[3] = {
        content: base64Content,
        message: args.message,
        sha: args.sha,
        branch: args.branch,
        new_branch: args.new_branch,
      };

      if (args.author_name && args.author_email) {
        options.author = {
          name: args.author_name,
          email: args.author_email,
        };
      }

      const result = await client.updateFile(args.owner, args.repo, args.path, options);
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

  delete_file: {
    description: 'Delete a file from a repository',
    inputSchema: z.object({
      owner: z.string().describe('Repository owner username'),
      repo: z.string().describe('Repository name'),
      path: z.string().describe('Path to the file'),
      message: z.string().describe('Commit message'),
      sha: z.string().describe('SHA of the file being deleted (get from get_file_contents)'),
      branch: z.string().optional().describe('Branch to commit to (defaults to default branch)'),
      new_branch: z.string().optional().describe('Create a new branch with this name'),
      author_name: z.string().optional().describe('Author name for the commit'),
      author_email: z.string().optional().describe('Author email for the commit'),
    }),
    handler: async (args: {
      owner: string;
      repo: string;
      path: string;
      message: string;
      sha: string;
      branch?: string;
      new_branch?: string;
      author_name?: string;
      author_email?: string;
    }) => {
      const client = getClient();

      const options: Parameters<typeof client.deleteFile>[3] = {
        message: args.message,
        sha: args.sha,
        branch: args.branch,
        new_branch: args.new_branch,
      };

      if (args.author_name && args.author_email) {
        options.author = {
          name: args.author_name,
          email: args.author_email,
        };
      }

      const result = await client.deleteFile(args.owner, args.repo, args.path, options);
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
};
