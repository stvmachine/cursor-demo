# MCP Setup Guide

## PDF Reader MCP Installation

This repo uses `@sylphx/pdf-reader-mcp` - a production-ready PDF processing server for AI agents.

### Installation

The package is already installed as a dev dependency:

```bash
npm install -D @sylphx/pdf-reader-mcp
```

### Configuration for Cursor

Add the following to your Cursor MCP settings (Cursor Settings → Features → MCP):

**Option 1: Using npx (Recommended)**
```json
{
  "mcpServers": {
    "pdf-reader": {
      "command": "npx",
      "args": ["-y", "@sylphx/pdf-reader-mcp"]
    }
  }
}
```

**Option 2: Using local installation**
```json
{
  "mcpServers": {
    "pdf-reader": {
      "command": "node",
      "args": [
        "node_modules/@sylphx/pdf-reader-mcp/dist/index.js"
      ],
      "cwd": "/Users/estebancamposvalenzuela/Projects/cursor-cline-demo"
    }
  }
}
```

### Usage

Once configured, you can use it in Cursor/Cline:

```
"Read and summarize docs/examples/demo-brief.pdf"
```

The MCP server will:
- Extract text from PDFs
- Extract metadata (page count, etc.)
- Extract images
- Process pages in parallel (5-10x faster)

### Features

- **5-10x faster** parallel processing
- **Y-coordinate content ordering** - preserves document layout
- **94%+ test coverage** - production-ready
- **Flexible paths** - absolute & relative, Windows/Unix support

### Resources

- Package: https://www.npmjs.com/package/@sylphx/pdf-reader-mcp
- GitHub: https://github.com/SylphxAI/pdf-reader-mcp

