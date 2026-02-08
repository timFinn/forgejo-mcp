#!/usr/bin/env node

import { Server } from '@modelcontextprotocol/sdk/server/index.js';
import { StdioServerTransport } from '@modelcontextprotocol/sdk/server/stdio.js';
import { StreamableHTTPServerTransport } from '@modelcontextprotocol/sdk/server/streamableHttp.js';
import {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} from '@modelcontextprotocol/sdk/types.js';
import express, { Request, Response } from 'express';
import { randomUUID } from 'crypto';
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

  // Store active transports and servers by session ID
  const sessions = new Map<string, { transport: StreamableHTTPServerTransport; server: Server }>();

  // Health check endpoint
  app.get('/health', (_req: Request, res: Response) => {
    res.json({ status: 'ok', mode: 'streamable-http' });
  });

  // Handle all MCP requests on /mcp endpoint
  // POST: Client sends JSON-RPC messages
  // GET: Client opens SSE stream for server-initiated messages
  // DELETE: Client terminates session
  app.all('/mcp', express.json(), async (req: Request, res: Response) => {
    const sessionId = req.headers['mcp-session-id'] as string | undefined;

    // Handle session termination
    if (req.method === 'DELETE') {
      if (sessionId && sessions.has(sessionId)) {
        const session = sessions.get(sessionId)!;
        await session.transport.close();
        sessions.delete(sessionId);
        res.status(200).end();
      } else {
        res.status(404).json({ error: 'Session not found' });
      }
      return;
    }

    // For POST requests, check if this is an existing session or new initialization
    if (req.method === 'POST') {
      // Check if this is an initialize request (new session)
      const body = req.body;
      const isInitialize = body?.method === 'initialize' ||
        (Array.isArray(body) && body.some((msg: { method?: string }) => msg.method === 'initialize'));

      if (isInitialize && !sessionId) {
        // New session - create transport and server
        const newSessionId = randomUUID();
        const transport = new StreamableHTTPServerTransport({
          sessionId: newSessionId,
          onsessioninitialized: () => {
            console.error(`Session initialized: ${newSessionId}`);
          },
        });
        const server = createServer();

        sessions.set(newSessionId, { transport, server });

        // Clean up on close
        transport.onclose = () => {
          console.error(`Session closed: ${newSessionId}`);
          sessions.delete(newSessionId);
        };

        await server.connect(transport);
        await transport.handleRequest(req, res);
        return;
      }

      // Existing session
      if (!sessionId) {
        res.status(400).json({ error: 'Missing Mcp-Session-Id header' });
        return;
      }

      const session = sessions.get(sessionId);
      if (!session) {
        res.status(404).json({ error: 'Session not found' });
        return;
      }

      await session.transport.handleRequest(req, res);
      return;
    }

    // Handle GET requests (SSE stream for server-initiated messages)
    if (req.method === 'GET') {
      if (!sessionId) {
        res.status(400).json({ error: 'Missing Mcp-Session-Id header' });
        return;
      }

      const session = sessions.get(sessionId);
      if (!session) {
        res.status(404).json({ error: 'Session not found' });
        return;
      }

      await session.transport.handleRequest(req, res);
      return;
    }

    res.status(405).json({ error: 'Method not allowed' });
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
