---

marp: true

theme: default

paginate: true

header: 'Cursor: AI-Powered Development'

footer: '© 2025'

---

<style>
@import 'theme.css';
</style>



<!-- _class: lead -->

# Cursor

## AI-Powered Development



**A practical guide to modern AI-assisted coding**





---



# Agenda



1. **Concepts & Differences** - Models, Editors, Agents, MCP

2. **Cursor Overview** - What it is and why it matters

3. **My Workflow** - How I use Cursor

4. **MCP in Practice** - Local vs remote, security, real tools

5. **ADR & Conventional Commits** - Documentation & standards





---



# 1. Concepts & Differences





---



## High-Level Overview



At a high level: a **model** (like an LLM) is the "brain", **tools** are things it can use (browser, editor, APIs), an **agent** is a system that decides when and how to use the model and tools to achieve goals, and **protocols like MCP** are standards for wiring these pieces together.



This talk is really about how Cursor glues those pieces together so the model can safely touch your repo, databases, and docs without you hand‑wiring every integration.





---



## Models (LLMs)



A large language model is a neural network trained on huge text datasets so it can predict the next token and thereby generate or transform text (and sometimes code, images, etc.).



LLMs by themselves are **"stateless calculators on text"**: given a prompt, they output text, but cannot directly hit APIs, browse, or remember long‑term unless wrapped by other components.





---



## Tools (browser, editor, APIs)



In modern AI systems, **"tools"** are external operations the model can call, like "browse the web", "run Python", "query a database", "edit this file", or "send an email".



A browser or editor becomes a tool when exposed via an API or function schema the model can invoke; the model doesn't "open Chrome" but calls a structured `search_web` or `edit_file` tool and gets back results it can read as text.





---



## Agents



An **AI agent** is software that uses one or more models plus tools, state, and logic to autonomously work toward goals (e.g., "triage support tickets", "refactor this codebase", "book travel").



Compared with a bare LLM, an agent usually adds:



- **Memory** (short- and sometimes long‑term state)

- **Planning** (breaking tasks into steps, prompt chaining)

- **Tool use** (deciding which tools to call and in what order)



so it can loop, observe results, and iterate instead of just answering once.





---



## MCP (Model Context Protocol)



**MCP** is an open standard that defines how AI clients (agents, assistants, IDE plugins) can connect to "servers" that expose tools and resources (like APIs, databases, docs, internal services).



**Core ideas:**



- **MCP servers**: backend services that offer MCP tools (callable actions) and resources (read‑only context like docs or DB views).

- **MCP clients/hosts**: apps like Claude Desktop, Cursor, or a custom agent that speak MCP to discover and use those tools/resources in a standardized way.



This gives a consistent, secure way for agents/LLMs to access external systems without bespoke integration each time.





---



## Other Key AI Concepts



**Retrieval-augmented generation (RAG):** Before asking the model to answer, the system searches a knowledge base or index, retrieves relevant documents, and injects them into the prompt so answers are grounded in up‑to‑date or proprietary data.



**Prompt chaining / workflows:** Instead of one big prompt, complex tasks are decomposed into a series of LLM calls where each step consumes and transforms the previous step's output, often orchestrated by an agent framework.



**Memory and context:** Systems often distinguish ephemeral context (the current conversation), short‑term task memory (what this agent is doing in this run), and long‑term memory (user profile, project knowledge) that can be retrieved via RAG or protocols like MCP.





---



# 2. Cursor Overview





---



## Cursor in One Sentence



**Cursor is a VS Code fork that bakes an agent, a code search/index layer, and MCP into the editor so you can treat your codebase + infra as a programmable environment from chat.**





---



## Core Pieces (Dev Mental Model)



- **Editor shell** – VS Code UX, extensions, LSPs, terminals, git, etc.  

- **Model runner** – Your chosen LLMs (cloud or local) + long-context orchestration.  

- **Project graph** – Internal index over files/symbols for "repo‑aware" reasoning.  

- **Agent runtime** – Multi-step plans, file edits, command execution, review diffs.  

- **MCP client** – Pluggable tools (PDF, Postgres, APIs, custom) exposed as structured actions.





---



## Cursor vs Traditional Tools



**Traditional:**

```text

You → Write code → Test → Commit

```



**With Cursor:**

```text

You → Describe task → AI agent executes → Review → Commit

```



**Faster iteration, fewer errors, consistent patterns**





---



# 3. My Workflow





---



## Repository Structure



```text

cursor-demo/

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


---



## Workflow Example



1. **Load rules** - "Act as senior full-stack dev"

2. **Describe task** - "Add feature X"

3. **AI agent executes** - Reads files, writes code, runs tests

4. **Review changes** - Check diffs

5. **Commit** - Uses conventional commit format



All of this runs "inside" your editor, with MCP tools providing safe access to extra context when needed.





---



# 4. MCP in Practice





---



## MCP Architecture in Cursor



When you enable MCP in Cursor:



- Cursor acts as the **MCP client/host**.

- It launches or connects to configured **MCP servers** (local or remote).

- The LLM never talks directly to the servers; Cursor mediates all tool calls.



This means you can swap models (Anthropic, OpenAI, local) without changing how tools are exposed, and you can swap tools without changing prompts.





---



## Local vs Remote MCP Servers



**Local MCP servers:**



- Run on your machine (often as child processes of Cursor).

- Great for: local files, git, personal scripts, dev DBs on localhost.

- Data stays on your box unless the server itself calls out.



**Remote MCP servers:**



- Run in your infra or a vendor's cloud, accessed over HTTP/SSE.

- Great for: shared production DBs, SaaS APIs, team-wide tools.

- Use auth (API keys, OAuth, SSO) and network controls like any other service.





---



## Security & Data Flow



**Key points you can tell a CTO:**



- The **MCP server** decides what it can access (files, DBs, APIs) and how it handles credentials.

- Cursor only sees **structured results** from tools and can choose what to send onward to the LLM.

- For sensitive data you can:

  - Keep servers local or on a private network.

  - Restrict tools to read-only / narrow scopes.

  - Use a local LLM so nothing leaves your environment.



MCP gives you a standard hook point for policies, logging, and least-privilege access around AI.





---



## What is MCP? (Recap)



**Model Context Protocol** - Extends AI with external tools



**Common MCP Servers:**

- **PDF readers** - Document processing

- **Database connectors** - PostgreSQL, MongoDB, etc.

- **API clients** - External API integrations

- **File systems** - Advanced file operations

- **Sequential thinking** - Task decomposition

- **Custom tools** - Your own integrations



**Makes AI more powerful by extending capabilities**





---



## PDF Reader MCP: @sylphx/pdf-reader-mcp



**Real implementation:**

- Production-ready MCP server

- 5–10x faster parallel processing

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

```text

"Read and summarize the key points from 

docs/examples/demo-brief.pdf"

```



**What happens:**

1. Cursor (MCP client) calls the `pdf-reader` tool.

2. MCP server extracts text from the PDF (parallel processing).

3. Server returns structured content (pages, sections).

4. Agent summarizes and answers questions on top of that.



You get "chat over PDFs" with strong guarantees about what the tool actually did.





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



No manual reading or copy-paste required.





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





---



## PostgreSQL MCP: Practical Queries



**Example prompts:**

```text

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





---



## Sequential Thinking: Why It Matters



**Use case:** Breaking down complex tasks



**Problem it solves:**

- Complex integrations require step-by-step planning.

- Agents can get overwhelmed with large tasks.

- Need structured thinking for intricate problems.



**How it works:**

- Forces AI to break tasks into manageable steps.

- Creates a thinking chain before execution.

- Ensures logical progression.

- Prevents skipping critical steps.





---



## Sequential Thinking: Example



```text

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



This is the kind of behaviour you *want* from an "AI pair‑programmer" instead of one-shot code dumps.





---



# 5. ADR & Conventional Commits





---



## Architecture Decision Records (ADR)



**Template:** `docs/templates/adr-template.md`



```text

- Status: Accepted

- Date: 2025-01-XX

- Context: Problem description

- Decision: Chosen approach

- Consequences: Trade-offs

```



With MCP + Cursor, the agent can pull context (code, DB schemas, discussion snippets) and draft ADRs that you then quickly review.





---



## ADR Example



**Prompt:**

```text

"Fill the ADR template to record the decision 

to use PostgreSQL for the demo database"

```



**Result:** Complete ADR file with:

- Context from discussion

- Decision rationale

- Consequences documented



Decisions are captured automatically, in the repo, not lost in Slack.





---



## Conventional Commits



**Format:**

```text

<type>[scope]: <description>



[optional body]

[optional footer]

```



**Types:** `feat`, `fix`, `docs`, `chore`, etc.



Cursor's rules + agent mean you get consistent commit messages without thinking about the exact syntax every time.





---



## Commit Example



**Prompt:**

```text

"Give me a conventional commit message 

summarizing the database schema changes"

```



**Output:**

```text

feat(database): add order_items table with foreign keys



- Add order_items table to support order line items

- Create foreign key relationships to orders and products

- Add indexes for query performance

```



Consistent, semantic, automated.





---



# Benefits Summary





---



## Why This Matters



✅ **Faster development** - Less boilerplate  

✅ **Consistent code** - Rules enforced  

✅ **Better docs** - ADRs auto-generated  

✅ **Type safety** - TypeScript and validation  

✅ **Less context switching** - Everything in one place





---



## Key Takeaways



1. **Agent model** = AI that executes, not just suggests  

2. **Rules** = Your team's knowledge, automated  

3. **MCP** = Safe, standard way to extend AI with any tool  

4. **Workflow** = Describe, review, commit  

5. **Standards** = ADRs and commits, automated





---



<!-- _class: lead -->

# Questions?



**Demo repository:**  

`github.com/yourusername/cursor-demo`



**Resources:**

- Cursor: cursor.sh

- MCP: modelcontextprotocol.io
