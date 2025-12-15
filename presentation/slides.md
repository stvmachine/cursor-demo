---
marp: true
theme: default
paginate: true
header: 'Cursor & Cline: AI-Powered Development'
footer: '© 2025'
---

<!-- _class: lead -->
# Cursor & Cline
## AI-Powered Development

**A practical guide to modern AI-assisted coding**

---

# Agenda

1. **Concepts & Differences** - Models, Editors, Agents, MCP
2. **Cursor Overview** - What it is and why it matters
3. **My Workflow** - How I use Cursor/Cline
4. **MCP Examples** - PDF Reader, Database Inspector, Sequential Thinking
5. **MCP Example: Swagger/OpenAPI** - API integration
6. **ADR & Conventional Commits** - Documentation & standards

---

# 1. Concepts & Differences

---

## The Stack: Models → Tools → Agents

**Models (LLMs)**
- Stateless text generators (GPT-4, Claude, etc.)
- Token-in, token-out
- No memory, no tools, no context persistence

**Tools**
- Extensions that call models
- Limited scope (autocomplete, chat, search)
- User-driven execution

**Agents**
- Autonomous systems that use models + tools
- Stateful, context-aware, goal-oriented
- Can execute actions, not just generate text

---

## Models: The Foundation

**What they are:**
- Large Language Models (LLMs) - neural networks trained on text
- Function: `(prompt, context) → tokens`
- Examples: GPT-4, Claude, Llama, Mistral

**Limitations:**
- No codebase awareness (unless you paste it)
- No tool execution (just text generation)
- No memory between calls
- No understanding of your project structure

**Use case:** Text generation, Q&A, code snippets

---

## Editors with AI: Inline Assistance

**Architecture:**
```
Editor → AI Service → Model → Suggestions → Editor
```

**Examples:**
- VS Code + GitHub Copilot
- IntelliJ + AI Assistant
- Cursor inline completions

**Characteristics:**
- **Reactive** - Triggers on typing
- **Local context** - Only sees open files
- **No execution** - Just suggestions
- **No project awareness** - Can't see full codebase

**Limitation:** You still write the code, AI just helps

---

## Browser-Based AI: Conversational Interface

**Architecture:**
```
Browser → API → Model → Response → Browser
```

**Examples:**
- ChatGPT web interface
- Claude web app
- Perplexity, etc.

**Characteristics:**
- **Stateless** - Each conversation is isolated
- **No tool access** - Can't read files, run commands
- **Manual context** - You paste code/docs
- **Generic responses** - No project-specific knowledge

**Use case:** Learning, brainstorming, code review (manual)

---

## Tools with AI: Integrated but Limited

**Architecture:**
```
Tool → AI Service → Model → Response → Tool UI
```

**Examples:**
- GitHub Copilot Chat (in VS Code)
- JetBrains AI Assistant
- Tabnine Chat

**Characteristics:**
- **Integrated** - Works within your editor
- **Limited context** - May see open files
- **No execution** - Can't run commands or edit files
- **Chat-based** - Conversational, not autonomous

**Limitation:** Still requires copy-paste workflow

---

## Agents: Autonomous Tool-Using Systems

**Architecture:**
```
Agent → Model → Tool Calls → Execution → Results → Model → Next Action
```

**Examples:**
- Cline (in Cursor)
- Aider
- Continue.dev
- AutoGPT-style systems

**Key Components:**
1. **LLM** - Decision making
2. **Tool registry** - Available actions (read file, write file, run command)
3. **State management** - Tracks context, goals, progress
4. **Execution engine** - Actually runs the tools

---

## Agents: What Makes Them Different

**Autonomous execution:**
- Can read files, write files, run commands
- Makes decisions about what to do next
- Iterates until goal is achieved

**Codebase awareness:**
- Indexes your project structure
- Understands dependencies and relationships
- Can search across entire codebase

**Stateful:**
- Remembers context across tool calls
- Tracks what it's done
- Can reason about progress

**Goal-oriented:**
- Takes high-level instructions
- Breaks down into steps
- Executes plan autonomously

---

## MCP: Model Context Protocol

**What it is:**
- Protocol for extending agents with external tools
- Standardized interface for tool integration
- Enables agents to use databases, APIs, file systems, etc.

**Architecture:**
```
Agent → MCP Client → MCP Server → External Tool → Results
```

**Why it matters:**
- Agents are only as powerful as their tools
- MCP standardizes tool integration
- Enables composable, extensible agents
- Extends AI capabilities beyond text generation

---

## Comparison Matrix

| Aspect | Model | Editor+AI | Browser AI | Tool+AI | Agent | Agent+MCP |
|--------|-------|-----------|------------|---------|-------|-----------|
| **Context** | None | Open files | Manual paste | Open files | Full codebase | Full + external |
| **Execution** | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| **Autonomy** | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |
| **Tool Access** | ❌ | ❌ | ❌ | ❌ | Built-in | Built-in + extensible |
| **State** | Stateless | Session | Conversation | Session | Persistent | Persistent |
| **Goal-oriented** | ❌ | ❌ | ❌ | ❌ | ✅ | ✅ |

---

## The Evolution Path

**Level 1: Models**
- Just text generation
- You do everything

**Level 2: Editor + AI**
- Inline suggestions
- You still write most code

**Level 3: Tools + AI**
- Chat interface in editor
- You copy-paste results

**Level 4: Agents**
- Autonomous execution
- You describe, agent does

**Level 5: Agents + MCP**
- Extensible capabilities
- Can use any external tool

---

# 2. Cursor Overview

---

## What is Cursor?

**Cursor = VS Code + AI Agent (Cline)**

- Full-featured code editor
- Built-in AI chat
- **Cline agent** for autonomous tasks
- Local rules system (`.cursor/rules/`)
- MCP (Model Context Protocol) support

---

## Key Features

✅ **Codebase-aware AI** - Understands your entire project
✅ **Rule-driven** - Follows your team's conventions
✅ **Tool execution** - Runs commands, edits files
✅ **MCP integration** - Extends with external tools
✅ **Privacy options** - Can use local models (Ollama)

---

## Cursor vs Traditional Tools

**Traditional:**
```
You → Write code → Test → Commit
```

**With Cursor:**
```
You → Describe task → Cline executes → Review → Commit
```

**Faster iteration, fewer errors, consistent patterns**

---

# 3. My Workflow

---

## Repository Structure

```
cursor-cline-demo/
├── .cursor/rules/          # Rule definitions
│   ├── 010-workflow.mdc
│   ├── 011-conventional-commits.mdc
│   └── ...
├── docs/
│   ├── workflow-guide.md   # Demo script
│   ├── examples/           # Sample assets
│   └── templates/          # ADR, commits
└── README.md
```

---

## Rule System

**Always-on rules:**
- Workflow guidelines
- Codebase structure
- General principles

**On-demand rules:**
- Conventional commits (when committing)
- Testing (when writing tests)
- Bug handling (when needed)

**Explicit loading:**
```
"Load 011-conventional-commits.mdc"
```

---

## Workflow Example

1. **Load rules** - "Act as senior full-stack dev"
2. **Describe task** - "Add feature X"
3. **Cline executes** - Reads files, writes code, runs tests
4. **Review changes** - Check diffs
5. **Commit** - Uses conventional commit format

**All following your rules automatically**

---

# 4. MCP Examples: Real-World Tools

---

## What is MCP?

**Model Context Protocol** - Extends AI with external tools

**Common MCP Servers:**
- **PDF readers** - Document processing
- **Database connectors** - PostgreSQL, MongoDB, etc.
- **API clients** - Swagger/OpenAPI integration
- **File systems** - Advanced file operations
- **Sequential thinking** - Task decomposition
- **Custom tools** - Your own integrations

**Makes AI more powerful by extending capabilities**

---

## PDF Reader MCP: @sylphx/pdf-reader-mcp

**Real implementation:**
- Production-ready MCP server
- 5-10x faster parallel processing
- 94%+ test coverage
- Y-coordinate content ordering

**Installation:**
```bash
npm install -D @sylphx/pdf-reader-mcp
```

**Cursor Configuration:**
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

---

## PDF Reader MCP: Usage

**Example prompt:**
```
"Read and summarize the key points from 
docs/examples/demo-brief.pdf"
```

**What happens:**
1. MCP server receives request
2. Extracts text from PDF (parallel processing)
3. Returns structured content to agent
4. Agent summarizes and answers questions

**Capabilities:**
- Extract full text
- Extract specific pages
- Extract metadata (page count, etc.)
- Extract images
- Preserve document layout (Y-coordinate ordering)

---

## PDF Example: Real Output

**Input:** `docs/examples/demo-brief.pdf` (Resume)

**MCP extracts:**
- Profile: Frontend-focused Senior Software Engineer
- Skills: React, TypeScript, Node.js, AWS, etc.
- Experience: 10+ years, multiple companies
- Education: Master's in Informatics Engineering

**Agent can then:**
- Summarize key points
- Answer specific questions
- Extract requirements
- Generate insights

**No manual reading or copy-paste required**

---

## PostgreSQL Database MCP: mcp-postgres

**Real implementation:**
- Production-ready MCP server for PostgreSQL
- Schema exploration and query execution
- Query optimization suggestions
- Type-safe database operations

**Installation:**
```bash
npm install -D mcp-postgres
```

**Cursor Configuration:**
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

---

## PostgreSQL MCP: Example Database

**Sample e-commerce database:**
- `users` - Customer information
- `products` - Product catalog
- `orders` - Customer orders
- `order_items` - Order line items

**Quick Setup:**
```bash
cd docs/examples/database
./setup.sh
```

**Setup files included:**
- `docs/examples/database/schema.sql` - Database schema
- `docs/examples/database/seed.sql` - Sample data
- `docs/examples/database/setup.sh` - Automated setup script

**Example queries:**
```
"Show me the schema for the cursor_demo database"
"List all tables and their columns"
"Find all orders for user alice@example.com"
"Suggest indexes to optimize query performance"
```

**Benefits:**
- Schema-aware code generation
- Query optimization suggestions
- Direct database exploration from Cursor
- Type-safe database operations

---

## Sequential Thinking MCP

**Real implementation:**
- Official MCP server from Model Context Protocol
- Forces structured problem-solving
- Breaks complex tasks into steps

**Installation:**
```bash
npx -y @modelcontextprotocol/server-sequential-thinking
```

**Cursor Configuration:**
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

**Use case:** Breaking down complex tasks

**Problem it solves:**
- Complex integrations require step-by-step planning
- Agents can get overwhelmed with large tasks
- Need structured thinking for intricate problems

**How it works:**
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

**Why it's essential:** Prevents rushed implementations

---

# 5. MCP Example: Swagger/OpenAPI

---

## OpenAPI Integration

**Use case:** Generate API clients from specs

**Example:**
```yaml
# docs/examples/sample-openapi.yaml
paths:
  /projects:
    get:
      summary: List projects
    post:
      summary: Create project
```

---

## Swagger MCP Workflow

**Prompt:**
```
"From docs/examples/sample-openapi.yaml, 
generate a TypeScript fetch wrapper for /projects"
```

**Cline:**
1. Reads OpenAPI spec
2. Understands endpoints
3. Generates typed client
4. Follows your code style

---

## Generated Code Example

```typescript
// Auto-generated from OpenAPI spec
export async function listProjects(): Promise<Project[]> {
  const response = await fetch('https://api.example.com/projects');
  return response.json();
}

export async function createProject(
  data: NewProject
): Promise<Project> {
  // Implementation follows spec
}
```

**Type-safe, spec-compliant, ready to use**

---

# 6. ADR & Conventional Commits

---

## Architecture Decision Records (ADR)

**Template:** `docs/templates/adr-template.md`

```
- Status: Accepted
- Date: 2025-01-XX
- Context: Problem description
- Decision: Chosen approach
- Consequences: Trade-offs
```

**Cline can fill ADRs from conversations**

---

## ADR Example

**Prompt:**
```
"Fill the ADR template to record the choice 
to expose /projects with POST/GET"
```

**Result:** Complete ADR file with:
- Context from discussion
- Decision rationale
- Consequences documented

**Decisions are captured automatically**

---

## Conventional Commits

**Format:**
```
<type>[scope]: <description>

[optional body]
[optional footer]
```

**Types:** `feat`, `fix`, `docs`, `chore`, etc.

**Cline follows this automatically**

---

## Commit Example

**Prompt:**
```
"Give me a conventional commit message 
summarizing the wrapper addition"
```

**Output:**
```
feat(api): add TypeScript client for /projects

Generated from OpenAPI spec with type safety
```

**Consistent, semantic, automated**

---

# Benefits Summary

---

## Why This Matters

✅ **Faster development** - Less boilerplate
✅ **Consistent code** - Rules enforced
✅ **Better docs** - ADRs auto-generated
✅ **Type safety** - From OpenAPI specs
✅ **Less context switching** - Everything in one place

---

## Key Takeaways

1. **Agent model** = AI that executes, not just suggests
2. **Rules** = Your team's knowledge, automated
3. **MCP** = Extend AI with any tool
4. **Workflow** = Describe, review, commit
5. **Standards** = ADRs and commits, automated

---

<!-- _class: lead -->
# Questions?

**Demo repository:**
`github.com/yourusername/cursor-cline-demo`

**Resources:**
- Cursor: cursor.sh
- Cline: github.com/sourcegraph/cline
- MCP: modelcontextprotocol.io

