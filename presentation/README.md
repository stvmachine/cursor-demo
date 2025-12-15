# Cursor & Cline Presentation

A Marp-based presentation about Cursor, Cline, and AI-powered development workflows.

## Quick Start (No Go Required!)

### Option 1: Marp CLI with npm (Recommended)

**First time setup:**
```bash
npm install
```

**Start the presentation server:**
```bash
npm start
```

This will start a server at http://localhost:8080 with live reload.

**Build static files:**
```bash
npm run build        # Build both HTML and PDF
npm run build:html   # Build HTML only
npm run build:pdf    # Build PDF only
```

### Option 2: Marp CLI (Global Install)

If you prefer a global installation:

```bash
# Install Marp CLI globally
npm install -g @marp-team/marp-cli

# Serve with live reload
marp slides.md --server

# Build HTML
marp slides.md --html -o dist/slides.html

# Build PDF
marp slides.md --pdf -o dist/slides.pdf
```

### Option 3: Go Server (Optional)

If you have Go installed, you can use the Go server:

```bash
go run server.go
```

**Options:**
- `-port 8080` - Change port (default: 8080)
- `-file slides.md` - Specify markdown file (default: slides.md)

### Option 4: Makefile

```bash
# Build HTML and PDF (requires Marp CLI)
make build

# Build HTML only
make html

# Build PDF only
make pdf

# Clean build artifacts
make clean
```

## Navigation

When viewing the presentation:

- **Arrow Right** or **Space** - Next slide
- **Arrow Left** - Previous slide

## Presentation Structure

1. **Concepts & Differences** - Agent Model, Editor, ChatGPT
2. **Cursor Overview** - What it is and why it matters
3. **My Workflow** - How I use Cursor/Cline
4. **MCP Example: PDF Reader** - Working with documents
5. **MCP Example: Swagger/OpenAPI** - API integration
6. **ADR & Conventional Commits** - Documentation & standards

## Customization

Edit `slides.md` to modify the presentation content. The file uses Marp markdown syntax:

- `---` separates slides
- `<!-- _class: lead -->` creates a title slide
- Standard markdown for content

## Requirements

- **Node.js 16+ and npm** (required for Marp CLI)
- **Go 1.19+** (optional, only if using the Go server)
- **Modern web browser** (Chrome, Firefox, Safari, Edge)

## Notes

- **Marp CLI** (via npm) is the recommended way to serve and build the presentation
- The Go server is optional and provides a basic markdown converter
- For full Marp features (themes, advanced formatting), use Marp CLI
- Marp CLI server includes live reload - changes to `slides.md` automatically refresh in the browser

