#!/usr/bin/env node

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import { StreamableHTTPServerTransport } from '@modelcontextprotocol/sdk/server/streamableHttp.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import express, { Request, Response } from 'express';
import { allTools, type ToolName } from './tools/index.js';
import { zodToJsonSchema } from './utils.js';

function createServer() {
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

  return server;
}

async function runStdio() {
  const server = createServer();
  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error('Forgejo MCP server running on stdio');
}

async function runHTTP() {
  const port = parseInt(process.env.PORT || '3000', 10);
  const app = express();

  // Create a single server and transport (stateless mode)
  const server = createServer();
  const transport = new StreamableHTTPServerTransport({
    sessionIdGenerator: undefined, // Stateless mode - no session tracking
  });

  await server.connect(transport);

  // Health check endpoint
  app.get('/health', (_req: Request, res: Response) => {
    res.json({ status: 'ok', mode: 'streamable-http' });
  });

  // Handle all MCP requests on /mcp endpoint
  app.post('/mcp', express.json(), async (req: Request, res: Response) => {
    try {
      await transport.handleRequest(req, res, req.body);
    } catch (error) {
      console.error('Error handling MCP request:', error);
      if (!res.headersSent) {
        res.status(500).json({
          jsonrpc: '2.0',
          error: {
            code: -32603,
            message: 'Internal server error',
          },
          id: null,
        });
      }
    }
  });

  // Handle DELETE for session termination (return 405 in stateless mode)
  app.delete('/mcp', (_req: Request, res: Response) => {
    res.status(405).json({ error: 'Session termination not supported in stateless mode' });
  });

  // Handle GET for SSE stream (return 405 in stateless mode)
  app.get('/mcp', (_req: Request, res: Response) => {
    res.status(405).json({ error: 'SSE streams not supported in stateless mode' });
  });

  app.listen(port, '0.0.0.0', () => {
    console.error(`Forgejo MCP server running on http://0.0.0.0:${port}`);
    console.error('  MCP endpoint: /mcp');
    console.error('  Health check: /health');
  });
}

async function main() {
  const url = process.env.FORGEJO_URL;
  const token = process.env.FORGEJO_TOKEN;
  const mode = process.env.TRANSPORT || 'stdio';

  if (!url) {
    console.error('Error: FORGEJO_URL environment variable is required');
    process.exit(1);
  }

  if (!token) {
    console.error('Error: FORGEJO_TOKEN environment variable is required');
    process.exit(1);
  }

  if (mode === 'http' || mode === 'sse') {
    await runHTTP();
  } else {
    await runStdio();
  }
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
