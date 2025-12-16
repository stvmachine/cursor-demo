---

marp: true
theme: default
paginate: true
header: 'Cursor: AI-Powered Development'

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
<!-- 
PRESENTER NOTES - Title Slide
- Timing: 5-10 seconds
- Speaking: "Welcome, I'm [name]. Today I'll show you how to turn your editor into an AI-powered agent runtime"
- New subtitle emphasizes the key value prop: "agent runtime"
- Pause for effect, let the title sink in
- Transition: "Let's start with the mental model"
-->

# Cursor

## AI-Powered Development

**How to turn your editor into an AI-powered agent runtime**



---

<!-- 
PRESENTER NOTES - The AI Stack: How It All Fits Together
- Timing: 40-45 seconds
- Speaking: "Let me show you how these pieces fit together"
- Walk through the diagram: "Model is the brain, Tools are capabilities, Agent orchestrates, MCP is the protocol"
- Key insight: "Without an agent, the model can't use tools. Without MCP, you'd have to hand-wire everything"
- Emphasize: "Cursor puts all of this inside your editor"
- Transition: "Let's break down each piece"
-->

## The AI Stack: How It All Fits Together

<img src="assets/ai-stack-diagram.svg" alt="AI Stack Diagram" style="max-width: 50%; height: auto; margin: 0 auto; display: block;" />




---

<!-- 
PRESENTER NOTES - Breaking Down Each Piece: Models
- Timing: 25-30 seconds
- Speaking: "Let's break down each piece. Models are neural networks trained on massive datasets"
- Key phrase: "stateless calculators on text" - emphasize this
- Important: "They can't hit APIs, browse, or remember - they just generate text"
- This is why we need agents and tools
- Transition: "Which brings us to tools"
-->

## Breaking Down Each Piece: Models

**Models (LLMs)** are neural networks trained on huge text datasets. They predict the next token to generate or transform text (and sometimes code, images, etc.).

**Key limitation**: LLMs are **"stateless calculators on text"**—they can't:
- Hit APIs or browse the web
- Remember long-term context
- Execute code or run commands
- Access databases or files

**They need an agent + tools to be useful.**

---

<!-- 
PRESENTER NOTES - Breaking Down Each Piece: Tools & Agents
- Timing: 30-35 seconds
- Speaking: "Tools are what the model can use - browser, editor, APIs, databases"
- Agent: "The orchestrator that decides when to use the model vs tools, plans steps, executes"
- Key insight: "Without an agent, the model can't coordinate multiple tools or plan multi-step tasks"
- Transition: "And MCP is how they all connect"
-->

## Breaking Down Each Piece: Tools & Agents

**Tools** are capabilities the model can use:
- Browser, editor, APIs, databases, file systems
- Each tool does one thing well (search, edit, query, etc.)

**Agents** are the orchestrators:
- Decide *when* to use the model vs. tools
- Plan multi-step tasks
- Execute actions and observe results
- Iterate until the goal is achieved

**Without an agent**, the model can't coordinate tools or plan complex tasks.

---

<!-- 
PRESENTER NOTES - Breaking Down Each Piece: MCP
- Timing: 25-30 seconds
- Speaking: "MCP is the protocol that connects everything - think USB-C for AI tools"
- Key concept: "Standardized way to expose tools as MCP servers"
- Mention: "PDF readers, databases, APIs - all pluggable via MCP"
- This is the "aha" moment - standardized wiring
- Transition: "Now let's see how Cursor puts it all together"
-->

## Breaking Down Each Piece: MCP

**MCP (Model Context Protocol)** is the standardized wiring:
- Open standard for connecting AI clients to tools
- Think "USB‑C for AI tools" — plug and play

**How it works**:
- Tools expose themselves as **MCP servers** (PDF readers, databases, APIs)
- AI clients (like Cursor) discover and connect via **MCP protocol**
- Agent can call tools through standardized, safe interfaces

**Without MCP**, you'd hand-wire every integration. With MCP, tools are pluggable.

---

<!-- 
PRESENTER NOTES - Section Header
- Timing: 3-5 seconds
- Speaking: "So what does this look like in practice?"
-->

# Cursor in Practice



---

<!-- 
PRESENTER NOTES - Cursor in One Sentence
- Timing: 20-25 seconds
- Speaking: "Cursor is a VS Code fork that bakes an agent, project index, and MCP into the editor"
- Key phrase: "Treat your codebase + infra as a programmable environment from chat"
- Contrast: "You talk in tasks, it plans edits, runs tools, shows you a patch - not just autocomplete"
- This is the core value proposition
- Transition: "Here's how it feels to use"
-->

## Cursor in One Sentence

**Cursor is a VS Code fork that bakes an agent, a project index, and MCP into the editor so you can treat your codebase + infra as a programmable environment from chat.**

You talk in tasks, it plans edits, runs tools, and shows you a patch instead of just sprinkling autocomplete.

---

<!-- 
PRESENTER NOTES - How It Feels to Use
- Timing: 40-45 seconds (this is the "wow" moment)
- Speaking: "Here's a concrete example: Migrate auth to JWT, keep RBAC semantics, update tests"
- Walk through what Cursor does:
  - "Scans relevant code via its index"
  - "Proposes a plan with steps and files"
  - "Edits multiple files and runs tests"
  - "Shows diffs and a conventional commit message"
- Key point: "You still review and commit, but search, boilerplate, and wiring are offloaded"
- This is the demo moment - emphasize the end-to-end flow
- Transition: "How does it know what to do? Rules."
-->

## How It Feels to Use

You: "Migrate auth to JWT, keep RBAC semantics, update tests."

Cursor:

- Scans relevant code via its index
- Proposes a plan (steps + files)
- Edits multiple files and runs tests
- Shows diffs + a conventional commit message

You still review and commit, but the search, boilerplate, and wiring across the repo are offloaded to the agent.

---

<!-- 
PRESENTER NOTES - Rules: Teaching Cursor Your Taste
- Timing: 25-30 seconds
- Speaking: "Rules live in .cursor/rules - think of it as team brain in markdown"
- Two types: "Always-on: workflow, architecture, code style"
- "On-demand: testing, bug-fix protocol, conventional commits"
- Key benefit: "You change the rules, not your prompts, and the agent adapts across the whole codebase"
- This is how you customize Cursor for your team
- Transition: "Now let's see MCP power-ups"
-->

## Rules: Teaching Cursor Your Taste

Rules live in `.cursor/rules/*.mdc` and act like **team brain in markdown**:

- **Always‑on**: workflow, architecture, code style.

- **On‑demand**: testing, bug‑fix protocol, conventional commits.

You change the rules, not your prompts, and the agent adapts across the whole codebase.

---

<!-- 
PRESENTER NOTES - Section Header
- Timing: 3-5 seconds
- Speaking: "Now let's see MCP in action"
-->

# MCP: Real Power-Ups



---

<!-- 
PRESENTER NOTES - Two Killer MCP Uses
- Timing: 35-40 seconds
- Speaking: "Two killer use cases for MCP"
- PDFs: "Turn PDFs into queryable docs - ask to compare RFPs and get a diff instead of skimming 40 pages"
- Postgres: "Database becomes a first-class tool - ask for slow queries and get both analysis and migration drafts"
- Key benefit: "The agent can actually read your docs and query your DB"
- This shows the power of MCP integration
- Transition: "One more safety feature..."
-->

## Two Killer MCP Uses

**PDFs as queryable docs**

- MCP PDF server turns `docs/*.pdf` into structured text.

- You can ask: *"Compare RFP‑A and RFP‑B requirements"* and get a diff instead of skimming 40 pages.

**Postgres as a first‑class tool**

- MCP Postgres exposes `schema`, `runQuery`, `suggestIndexes`.

- You can say: *"Show slow queries and propose indexes"* and get both analysis and migration drafts.

---

<!-- 
PRESENTER NOTES - Sequential Thinking (Safety Rails)
- Timing: 20-25 seconds (if time allows)
- Speaking: "One more MCP tool: Sequential Thinking - safety rails for risky changes"
- Key benefit: "Forces the agent to plan before executing - fewer yolo refactors"
- Use case: "Great for payments, auth, data migrations - more reviewable steps"
- For 5-min version: Can skip if running short on time
-->

<!-- skip if short on time -->

## Sequential Thinking (Safety Rails)

- MCP "sequential thinking" forces the agent to write a step‑by‑step plan before touching code.

- Great for risky changes: payments, auth, data migrations—fewer "yolo refactors", more reviewable steps.

---

<!-- 
PRESENTER NOTES - Hygiene on Autopilot
- Timing: 20-25 seconds
- Speaking: "Finally, documentation and standards happen automatically"
- ADRs: "Cursor drafts Architecture Decision Records from context - you just edit and commit"
- Commits: "Conventional commit messages generated automatically"
- Key benefit: "Future-you friendly history and docs almost for free"
- This shows the long-term value
- Transition: "Questions?"
-->

## Hygiene on Autopilot

- **ADRs** – Cursor can draft Architecture Decision Records from the current context; you just edit and commit.

- **Conventional commits** – The agent turns "what changed" into clean `feat/fix/docs` messages.

You get future‑you friendly history and docs almost "for free".

---

<!-- 
PRESENTER NOTES - Questions Slide
- Timing: 5 seconds (then Q&A)
- Speaking: "Questions?"
- Have demo ready if asked
- Resources: cursor.sh, modelcontextprotocol.io
- Demo repo: github.com/yourusername/cursor-demo
-->

<!-- _class: lead -->

# Questions?

**Demo repository:**  

`github.com/yourusername/cursor-demo`

**Resources:**

- Cursor: cursor.sh

- MCP: modelcontextprotocol.io
