.PHONY: serve build pdf html help

# Default target
help:
	@echo "Available targets:"
	@echo "  serve    - Run Go server (default: port 8080)"
	@echo "  build    - Build HTML and PDF using Marp CLI"
	@echo "  html     - Build HTML only"
	@echo "  pdf      - Build PDF only"
	@echo "  clean    - Remove build artifacts"

# Run Go server
serve:
	@echo "Starting Go server..."
	@go run server.go

# Build all formats (requires Marp CLI)
build: html pdf

# Build HTML
html:
	@echo "Building HTML..."
	@mkdir -p dist
	@marp slides.md --html -o dist/slides.html

# Build PDF
pdf:
	@echo "Building PDF..."
	@mkdir -p dist
	@marp slides.md --pdf -o dist/slides.pdf

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf dist

