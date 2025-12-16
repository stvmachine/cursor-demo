---

marp: true

theme: default

paginate: true

header: 'Cursor: AI-Powered Development'

footer: '© 2025'

---

<style>
/* Custom Color Theme for Cursor Presentation */

:root {
  --primary: #6366f1;        /* Indigo - modern tech feel */
  --primary-dark: #4f46e5;
  --primary-light: #818cf8;
  --accent: #10b981;         /* Emerald green - success/action */
  --accent-orange: #f59e0b;  /* Amber - highlights */
  --accent-purple: #8b5cf6;  /* Purple - MCP/advanced features */
  --bg-dark: #1e293b;        /* Dark slate - backgrounds */
  --bg-light: #f8fafc;       /* Light slate - light backgrounds */
  --text-primary: #0f172a;   /* Dark text */
  --text-secondary: #475569; /* Medium text */
  --code-bg: #1e293b;        /* Dark code blocks */
  --code-text: #e2e8f0;      /* Light code text */
  --border: #e2e8f0;         /* Borders */
}

section {
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
  color: var(--text-primary);
  padding: 70px 80px 70px 80px !important;
  overflow: visible;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  box-sizing: border-box;
  min-height: 100%;
}

section.lead {
  background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
  color: white;
  padding: 70px 80px 70px 80px !important;
  overflow: visible;
  display: flex;
  flex-direction: column;
  justify-content: center;
  box-sizing: border-box;
  min-height: 100%;
}

section.lead h1 {
  color: white;
  text-shadow: 2px 2px 4px rgba(0,0,0,0.2);
}

section.lead h2 {
  color: white;
}

section.lead p {
  color: white;
}

section.lead strong {
  color: white;
}

h1 {
  color: var(--primary-dark);
  border-bottom: 3px solid var(--primary);
  padding-bottom: 0.5rem;
}

h2 {
  color: var(--primary);
}

h3 {
  color: var(--primary-dark);
}

strong {
  color: var(--primary-dark);
}

code {
  background: var(--code-bg);
  color: var(--code-text);
  padding: 0.2rem 0.5rem;
  border-radius: 4px;
  font-family: 'Fira Code', 'Courier New', monospace;
}

pre {
  background: var(--code-bg);
  color: var(--code-text);
  border-left: 4px solid var(--accent);
  border-radius: 6px;
}

blockquote {
  border-left: 4px solid var(--accent-purple);
  background: rgba(139, 92, 246, 0.1);
  padding: 1rem;
  border-radius: 4px;
}

ul li::marker {
  color: var(--primary);
}

ol li::marker {
  color: var(--primary);
}

table {
  border-collapse: collapse;
}

th {
  background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
  color: white;
}

td {
  border-bottom: 1px solid var(--border);
}

/* Accent colors for special elements */
mark {
  background: var(--accent-orange);
  color: var(--text-primary);
  padding: 0.1rem 0.3rem;
  border-radius: 3px;
}

/* Section dividers with gradient */
section:not(.lead)::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, var(--primary) 0%, var(--accent) 50%, var(--accent-purple) 100%);
  z-index: 1;
}

/* Ensure content doesn't get cut off */
section * {
  max-width: 100%;
  word-wrap: break-word;
}

/* Better spacing for lists and paragraphs */
section ul, section ol {
  margin: 0.3em 0;
  padding-left: 1.5em;
}

section li {
  margin: 0.2em 0;
  line-height: 1.3;
}

section p {
  margin: 0.3em 0;
  line-height: 1.3;
}

/* Ensure content area accounts for header/footer */
section > *:not(header):not(footer) {
  margin-top: 0;
  margin-bottom: 0.3em;
}

section > *:not(header):not(footer):last-child {
  margin-bottom: 0;
}

/* Reduce spacing in lists */
section ul p, section ol p {
  margin: 0.2em 0;
}

/* Code blocks should scroll if needed */
pre {
  max-height: 400px;
  overflow-y: auto;
  padding: 1rem;
}

/* Ensure headers don't overflow */
h1 {
  font-size: 2.5em;
  margin-top: 0;
  margin-bottom: 0.3em;
  line-height: 1.2;
}

h2 {
  font-size: 1.8em;
  margin-top: 0.3em;
  margin-bottom: 0.3em;
  line-height: 1.3;
}

/* Header and footer styling - ensure they don't overlap content */
header {
  color: white;
  border-bottom: 1px solid rgba(255, 255, 255, 0.2);
  padding: 10px 20px;
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
  height: auto;
  min-height: 40px;
  box-sizing: border-box;
  background: linear-gradient(135deg, var(--primary) 0%, var(--primary-dark) 100%);
  backdrop-filter: blur(4px);
}

section.lead header {
  background: rgba(79, 70, 229, 0.95);
  color: white;
}

footer {
  color: var(--text-secondary);
  border-top: 1px solid var(--border);
  padding: 10px 20px;
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  z-index: 10;
  height: auto;
  min-height: 40px;
  box-sizing: border-box;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(4px);
}

section.lead footer {
  background: rgba(79, 70, 229, 0.95);
  color: white;
  border-top: 1px solid rgba(255, 255, 255, 0.2);
}

/* Special styling for agenda and lists */
section ul li strong {
  color: var(--accent);
}

/* Code block improvements */
pre code {
  background: transparent;
  padding: 0;
}

/* Highlight important callouts */
section p:has(strong:first-child) {
  background: rgba(99, 102, 241, 0.1);
  padding: 1rem;
  border-radius: 6px;
  border-left: 4px solid var(--primary);
  margin: 1em 0;
}

/* Ensure proper spacing for content areas */
section > *:first-child {
  margin-top: 0;
}

section > *:last-child {
  margin-bottom: 0;
}

/* Better text block handling */
section blockquote,
section pre,
section code {
  margin: 0.75em 0;
}
</style>



<!-- _class: lead -->

# Cursor

## AI-Powered Development



**A practical guide to modern AI-assisted coding**




---

# Agenda



1. **Concepts** - Models, MCP (3-4 min)
2. **Cursor** - What it is and why it matters (2-3 min)
3. **Workflow** - How I use Cursor (3-4 min)
4. **MCP Examples** - PDFs & Databases (3-4 min)
5. **ADR & Commits** - Documentation & standards (1-2 min)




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

## MCP (Model Context Protocol)



**MCP** is an open standard that defines how AI clients (agents, assistants, IDE plugins) can connect to "servers" that expose tools and resources (like APIs, databases, docs, internal services).

**MCP servers** <-> **MCP clients/hosts**


<!-- skip if short on time -->
<!-- 
- **MCP Server**: 
backend services that offer MCP tools (callable actions) and resources (read‑only context like docs or DB views). 
- **MCP clients/hosts**: 
apps like Claude Desktop, Cursor, or a custom agent that speak MCP to discover and use those tools/resources in a standardized way.
-->


---

# 2. Cursor Overview




---

## Cursor in One Sentence



**Cursor is a VS Code fork that bakes an agent, a code search/index layer, and MCP into the editor so you can treat your codebase + infra as a programmable environment from chat.**




---

## What Makes Cursor Different



**Traditional AI coding assistants:**
- Suggest code snippets
- Require copy-paste
- No context of your full codebase
- Can't execute or test



**Cursor:**
- **Executes** multi-step plans
- **Understands** your entire repo (project graph)
- **Uses tools** via MCP (databases, PDFs, APIs)
- **Runs tests** and shows you diffs before committing




---

## How to Think About Cursor

**"AI pair programmer that actually runs in your editor"**

- **Editor shell** – VS Code UX, extensions, LSPs, terminals, git
- **Model runner** – Your chosen LLMs (cloud or local) + long-context orchestration
- **Project graph** – Internal index over files/symbols for "repo‑aware" reasoning
- **Agent runtime** – Multi-step plans, file edits, command execution, review diffs
- **MCP client** – Pluggable tools (PDF, Postgres, APIs, custom) exposed as structured actions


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



Rules are markdown files that guide the agent's behavior automatically.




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


The agent reads these rules and applies them without you having to repeat instructions.




---

## Workflow Example



**End-to-end story: "Add usage-based billing to an existing monolith"**



1. **Describe task** - "Add feature X" in natural language
2. **AI agent executes** - Reads files, understands existing billing code, writes new code, runs tests
3. **Review changes** - Check diffs, agent explains what it did
4. **Commit** - Agent generates conventional commit message automatically


All of this runs "inside" your editor, with MCP tools providing safe access to extra context when needed.




---

# 4. MCP in Practice




---

## MCP in Cursor: Two Killer Uses

**PDFs as queryable data**
- MCP PDF server turns `docs/*.pdf` into structured text the agent can search and summarise.

**Postgres as a first‑class tool**
- You ask: "Find slow queries and propose indexes"; the agent inspects schema + stats and drafts migrations.




---

## PDF Reader MCP: What Actually Happens



**Example prompt:**
```text
"Read and summarize the key points from 
docs/examples/demo-brief.pdf"
```



**What happens:**
1. Cursor (MCP client) calls the `pdf-reader` tool
2. MCP server extracts text from the PDF (parallel processing)
3. Server returns structured content (pages, sections)
4. Agent summarizes and answers questions on top of that



You get "chat over PDFs" with strong guarantees about what the tool actually did.




---

## PostgreSQL MCP: What Actually Happens



**Example prompts:**
```text
"Show me the schema for the cursor_demo database"
"Find all orders for user alice@example.com"
"Suggest indexes to optimize query performance"
```



**What happens:**
1. Agent calls MCP Postgres tools (`get_schema`, `query_data`)
2. Server executes queries safely (read-only by default)
3. Results come back as structured data
4. Agent uses this to generate code, migrations, or insights



**Benefits:** Schema-aware code generation, query optimization, direct database exploration from Cursor.




---

<!-- skip if short on time -->

## Sequential Thinking MCP (Optional)



- Forces the agent to write a step‑by‑step plan before touching code.
- Great for multi‑system changes: auth, payments, data pipelines.
- In practice: fewer "hallucinated" big‑bang edits, more reviewable, incremental steps.




---

# 5. ADR & Conventional Commits




---

## ADRs & Conventional Commits (on Autopilot)



**ADRs** – Cursor pulls context (code, DB, discussion) and drafts Architecture Decision Records into a template; you review and tweak.

**Conventional commits** – Rules + agent generate consistent `feat/fix/docs` messages from a natural language summary of the change.

**Result:** decisions and history stay structured without extra effort from the team.

---

<!-- _class: lead -->

# Questions?



**Demo repository:**  
`github.com/yourusername/cursor-demo`


**Resources:**
- Cursor: cursor.sh
- MCP: modelcontextprotocol.io
