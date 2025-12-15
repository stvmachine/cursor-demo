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

## PostgreSQL Database MCP

This repo uses `mcp-postgres` - a Model Context Protocol server for PostgreSQL database operations.

### Installation

The package is already installed as a dev dependency:

```bash
npm install -D mcp-postgres
```

### Setup Example Database

We've included a sample database setup in `docs/examples/database/`:

**Quick setup (recommended):**
```bash
cd docs/examples/database
./setup.sh
```

**Manual setup:**
1. Create the database:
```bash
psql postgres
CREATE DATABASE cursor_demo;
CREATE USER demo_user WITH PASSWORD 'demo_password';
GRANT ALL PRIVILEGES ON DATABASE cursor_demo TO demo_user;
\q
```

2. Load schema and data:
```bash
psql -d cursor_demo -f docs/examples/database/schema.sql
psql -d cursor_demo -f docs/examples/database/seed.sql
```

See `docs/examples/database/README.md` for detailed setup instructions.

### Configuration for Cursor

Add the following to your Cursor MCP settings (Cursor Settings → Features → MCP):

**Option 1: Using environment variables**
```json
{
  "mcpServers": {
    "postgres": {
      "command": "npx",
      "args": ["-y", "mcp-postgres@latest"],
      "env": {
        "DB_HOST": "localhost",
        "DB_PORT": "5432",
        "DB_USER": "demo_user",
        "DB_PASSWORD": "demo_password",
        "DB_NAME": "cursor_demo"
      }
    }
  }
}
```

**Option 2: Using DATABASE_URL**
```json
{
  "mcpServers": {
    "postgres": {
      "command": "npx",
      "args": ["-y", "mcp-postgres@latest"],
      "env": {
        "DATABASE_URL": "postgresql://demo_user:demo_password@localhost:5432/cursor_demo"
      }
    }
  }
}
```

### Usage

Once configured, you can use it in Cursor/Cline:

```
"Show me the schema for the cursor_demo database"
"List all tables and their columns"
"Find all orders for user alice@example.com"
"Suggest indexes to optimize query performance"
"Generate a query to find the top-selling products"
```

### Features

- **Schema exploration** - List tables, columns, indexes
- **Query execution** - Run SQL queries safely
- **Query optimization** - Get suggestions for better performance
- **Type-safe operations** - Understands your database structure

### Resources

- Package: https://www.npmjs.com/package/mcp-postgres
- Example database: `docs/examples/database/`

## Other Useful MCP Servers

### Sequential Thinking MCP

### Sequential Thinking MCP

**Use case:** Breaking down complex tasks into manageable steps

**Installation:**

```bash
# Using npx (no installation needed)
npx -y @modelcontextprotocol/server-sequential-thinking
```

**Configuration for Cursor:**

Add to your Cursor MCP settings:

```json
{
  "mcpServers": {
    "sequential-thinking": {
      "command": "npx",
      "args": ["-y", "@modelcontextprotocol/server-sequential-thinking"]
    }
  }
}
```

**Why it's useful:**
- Forces AI to break tasks into manageable steps
- Creates a thinking chain before execution
- Ensures logical progression
- Prevents skipping critical steps

**Example:**
```
Task: "Integrate payment API with user management"

Sequential Thinking breaks it down:
1. Analyze payment API documentation
2. Review user management schema
3. Design data flow between systems
4. Implement authentication layer
5. Create transaction logging
6. Add error handling
7. Write integration tests
```

**Resources:**
- Package: https://www.npmjs.com/package/@modelcontextprotocol/server-sequential-thinking

