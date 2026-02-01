#!/usr/bin/env node

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import { allTools, type ToolName } from './tools/index.js';
import { zodToJsonSchema } from './utils.js';

const server = new Server(
  {
    name: 'forgejo-mcp',
    version: '1.0.0',
  },
  {
    capabilities: {
      tools: {},
    },
  }
);

server.setRequestHandler(ListToolsRequestSchema, async () => {
  const tools = Object.entries(allTools).map(([name, tool]) => ({
    name,
    description: tool.description,
    inputSchema: zodToJsonSchema(tool.inputSchema),
  }));

  return { tools };
});

server.setRequestHandler(CallToolRequestSchema, async (request) => {
  const { name, arguments: args } = request.params;

  if (!(name in allTools)) {
    throw new Error(`Unknown tool: ${name}`);
  }

  const tool = allTools[name as ToolName];

  try {
    const validatedArgs = tool.inputSchema.parse(args || {});
    const result = await tool.handler(validatedArgs as never);
    return result;
  } catch (error) {
    const errorMessage = error instanceof Error ? error.message : String(error);
    return {
      content: [
        {
          type: 'text' as const,
          text: `Error: ${errorMessage}`,
        },
      ],
      isError: true,
    };
  }
});

async function main() {
  const url = process.env.FORGEJO_URL;
  const token = process.env.FORGEJO_TOKEN;

  if (!url) {
    console.error('Error: FORGEJO_URL environment variable is required');
    process.exit(1);
  }

  if (!token) {
    console.error('Error: FORGEJO_TOKEN environment variable is required');
    process.exit(1);
  }

  const transport = new StdioServerTransport();
  await server.connect(transport);

  console.error('Forgejo MCP server running on stdio');
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
