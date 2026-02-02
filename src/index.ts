#!/usr/bin/env node

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import { SSEServerTransport } from '@modelcontextprotocol/sdk/server/sse.js';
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

async function runSSE() {
  const port = parseInt(process.env.PORT || '3000', 10);
  const app = express();

  // Store active transports by session ID
  const transports = new Map<string, SSEServerTransport>();

  // Health check endpoint
  app.get('/health', (_req: Request, res: Response) => {
    res.json({ status: 'ok', mode: 'sse' });
  });

  // SSE endpoint for MCP connections
  app.get('/sse', async (req: Request, res: Response) => {
    console.error('New SSE connection');

    const transport = new SSEServerTransport('/message', res);
    const server = createServer();

    // Store transport with session ID
    const sessionId = transport.sessionId;
    transports.set(sessionId, transport);

    // Clean up on close
    res.on('close', () => {
      console.error(`SSE connection closed: ${sessionId}`);
      transports.delete(sessionId);
    });

    await server.connect(transport);
  });

  // Message endpoint for client-to-server communication
  app.post('/message', express.json(), async (req: Request, res: Response) => {
    const sessionId = req.query.sessionId as string;

    if (!sessionId) {
      res.status(400).json({ error: 'Missing sessionId query parameter' });
      return;
    }

    const transport = transports.get(sessionId);
    if (!transport) {
      res.status(404).json({ error: 'Session not found' });
      return;
    }

    try {
      await transport.handlePostMessage(req, res);
    } catch (error) {
      console.error('Error handling message:', error);
      res.status(500).json({ error: 'Internal server error' });
    }
  });

  app.listen(port, '0.0.0.0', () => {
    console.error(`Forgejo MCP server running on http://0.0.0.0:${port}`);
    console.error('  SSE endpoint: /sse');
    console.error('  Message endpoint: /message');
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

  if (mode === 'sse') {
    await runSSE();
  } else {
    await runStdio();
  }
}

main().catch((error) => {
  console.error('Fatal error:', error);
  process.exit(1);
});
