package main

import (
	"flag"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var (
	port     = flag.Int("port", 8080, "Port to serve on")
	markdown = flag.String("file", "slides.md", "Marp markdown file")
	theme    = flag.String("theme", "default", "Marp theme")
)

const htmlTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Cursor & Cline Presentation</title>
    <script src="https://cdn.jsdelivr.net/npm/@marp-team/marp-core@latest/lib/browser.js"></script>
    <style>
        body {
            margin: 0;
            padding: 0;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
        }
        .marp {
            width: 100vw;
            height: 100vh;
        }
        section {
            display: flex;
            flex-direction: column;
            justify-content: center;
            align-items: center;
            padding: 2rem;
            page-break-after: always;
            min-height: 100vh;
            box-sizing: border-box;
        }
        section.lead {
            text-align: center;
        }
        h1 { font-size: 3rem; margin: 0.5rem 0; }
        h2 { font-size: 2rem; margin: 0.5rem 0; }
        h3 { font-size: 1.5rem; margin: 0.5rem 0; }
        code {
            background: #f4f4f4;
            padding: 0.2rem 0.4rem;
            border-radius: 3px;
            font-family: 'Courier New', monospace;
        }
        pre {
            background: #f4f4f4;
            padding: 1rem;
            border-radius: 5px;
            overflow-x: auto;
            max-width: 90%;
        }
        table {
            border-collapse: collapse;
            width: 80%;
            margin: 1rem 0;
        }
        th, td {
            border: 1px solid #ddd;
            padding: 0.75rem;
            text-align: left;
        }
        th {
            background-color: #4CAF50;
            color: white;
        }
        ul, ol {
            text-align: left;
            max-width: 80%;
        }
    </style>
</head>
<body>
    <div class="marp">
        {{.Content}}
    </div>
    <script>
        // Simple slide navigation
        let currentSlide = 0;
        const slides = document.querySelectorAll('section');
        
        function showSlide(n) {
            slides[currentSlide].style.display = 'none';
            currentSlide = (n + slides.length) % slides.length;
            slides[currentSlide].style.display = 'flex';
            window.scrollTo(0, 0);
        }
        
        document.addEventListener('keydown', (e) => {
            if (e.key === 'ArrowRight' || e.key === ' ') {
                showSlide(currentSlide + 1);
            } else if (e.key === 'ArrowLeft') {
                showSlide(currentSlide - 1);
            }
        });
        
        // Show first slide
        slides.forEach((s, i) => {
            s.style.display = i === 0 ? 'flex' : 'none';
        });
    </script>
</body>
</html>`

func convertMarkdownToHTML(mdFile string) (string, error) {
	// Read markdown file
	content, err := os.ReadFile(mdFile)
	if err != nil {
		return "", fmt.Errorf("failed to read markdown file: %w", err)
	}

	// Remove frontmatter if present
	contentStr := string(content)
	if strings.HasPrefix(contentStr, "---\n") {
		parts := strings.SplitN(contentStr, "---\n", 3)
		if len(parts) >= 3 {
			contentStr = parts[2]
		}
	}

	// Split by slide separator (---)
	slides := strings.Split(contentStr, "\n---\n")
	
	var htmlSlides []string
	for i, slide := range slides {
		slide = strings.TrimSpace(slide)
		if slide == "" {
			continue
		}
		
		// Parse slide content
		lines := strings.Split(slide, "\n")
		var html strings.Builder
		
		// Check for lead class
		if strings.Contains(slide, "<!-- _class: lead -->") {
			html.WriteString(`<section class="lead">`)
		} else {
			html.WriteString(`<section>`)
		}
		
		inCodeBlock := false
		var codeBlock strings.Builder
		var codeLang string
		inList := false
		listType := ""
		
		for j, line := range lines {
			originalLine := line
			line = strings.TrimRight(line, " \t")
			
			// Skip HTML comments
			if strings.HasPrefix(strings.TrimSpace(line), "<!--") {
				continue
			}
			
			// Handle code blocks
			if strings.HasPrefix(line, "```") {
				if inCodeBlock {
					// End code block
					html.WriteString(fmt.Sprintf("<pre><code class=\"language-%s\">%s</code></pre>\n", codeLang, template.HTMLEscapeString(codeBlock.String())))
					codeBlock.Reset()
					inCodeBlock = false
					codeLang = ""
				} else {
					// Start code block
					inCodeBlock = true
					codeLang = strings.TrimPrefix(line, "```")
					if codeLang == "" {
						codeLang = "text"
					}
				}
				continue
			}
			
			if inCodeBlock {
				codeBlock.WriteString(originalLine)
				codeBlock.WriteString("\n")
				continue
			}
			
			// Handle empty lines
			if line == "" {
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				continue
			}
			
			// Headers
			if strings.HasPrefix(line, "# ") {
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				html.WriteString(fmt.Sprintf("<h1>%s</h1>\n", processInlineMarkdown(strings.TrimPrefix(line, "# "))))
			} else if strings.HasPrefix(line, "## ") {
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				html.WriteString(fmt.Sprintf("<h2>%s</h2>\n", processInlineMarkdown(strings.TrimPrefix(line, "## "))))
			} else if strings.HasPrefix(line, "### ") {
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				html.WriteString(fmt.Sprintf("<h3>%s</h3>\n", processInlineMarkdown(strings.TrimPrefix(line, "### "))))
			} else if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
				// Unordered list
				if !inList || listType != "ul" {
					if inList {
						html.WriteString(fmt.Sprintf("</%s>\n", listType))
					}
					html.WriteString("<ul>\n")
					inList = true
					listType = "ul"
				}
				html.WriteString(fmt.Sprintf("<li>%s</li>\n", processInlineMarkdown(strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* "))))
			} else if matched := matchOrderedList(line); matched != "" {
				// Ordered list
				if !inList || listType != "ol" {
					if inList {
						html.WriteString(fmt.Sprintf("</%s>\n", listType))
					}
					html.WriteString("<ol>\n")
					inList = true
					listType = "ol"
				}
				html.WriteString(fmt.Sprintf("<li>%s</li>\n", processInlineMarkdown(matched)))
			} else if strings.HasPrefix(line, "|") && strings.Contains(line, "|") {
				// Table row
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				if j > 0 && !strings.HasPrefix(lines[j-1], "|") {
					html.WriteString("<table>\n")
				}
				cells := strings.Split(line, "|")
				html.WriteString("<tr>")
				for _, cell := range cells {
					cell = strings.TrimSpace(cell)
					if cell == "" {
						continue
					}
					// Check if header row (next line has |---|)
					if j+1 < len(lines) && strings.Contains(lines[j+1], "---") {
						html.WriteString(fmt.Sprintf("<th>%s</th>", processInlineMarkdown(cell)))
					} else {
						html.WriteString(fmt.Sprintf("<td>%s</td>", processInlineMarkdown(cell)))
					}
				}
				html.WriteString("</tr>\n")
				// Close table if next line is not a table row
				if j+1 >= len(lines) || (!strings.HasPrefix(strings.TrimSpace(lines[j+1]), "|") && !strings.Contains(lines[j+1], "---")) {
					html.WriteString("</table>\n")
				}
			} else if strings.Contains(line, "---") && strings.Count(line, "-") > 3 {
				// Table separator, skip
				continue
			} else if line != "" {
				if inList {
					html.WriteString(fmt.Sprintf("</%s>\n", listType))
					inList = false
				}
				html.WriteString(fmt.Sprintf("<p>%s</p>\n", processInlineMarkdown(line)))
			}
		}
		
		// Close any open lists
		if inList {
			html.WriteString(fmt.Sprintf("</%s>\n", listType))
		}
		
		html.WriteString("</section>")
		htmlSlides = append(htmlSlides, html.String())
		
		// Limit for safety
		if i > 100 {
			break
		}
	}
	
	return strings.Join(htmlSlides, "\n"), nil
}

func matchOrderedList(line string) string {
	// Match "1. " or "1) " pattern
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < 3 {
		return ""
	}
	
	// Check for "number. " or "number) "
	for i := 0; i < len(trimmed) && i < 10; i++ {
		if trimmed[i] >= '0' && trimmed[i] <= '9' {
			if i+1 < len(trimmed) {
				if trimmed[i+1] == '.' && i+2 < len(trimmed) && trimmed[i+2] == ' ' {
					return strings.TrimSpace(trimmed[i+3:])
				}
				if trimmed[i+1] == ')' && i+2 < len(trimmed) && trimmed[i+2] == ' ' {
					return strings.TrimSpace(trimmed[i+3:])
				}
			}
		} else {
			break
		}
	}
	return ""
}

func processInlineMarkdown(text string) string {
	// Process inline markdown: **bold**, *italic*, `code`, [links](url)
	result := template.HTMLEscapeString(text)
	
	// Bold: **text** - replace pairs of **
	for strings.Contains(result, "**") {
		start := strings.Index(result, "**")
		if start == -1 {
			break
		}
		end := strings.Index(result[start+2:], "**")
		if end == -1 {
			break
		}
		end += start + 2
		boldText := result[start+2 : end]
		result = result[:start] + "<strong>" + boldText + "</strong>" + result[end+2:]
	}
	
	// Inline code: `code`
	for strings.Contains(result, "`") {
		start := strings.Index(result, "`")
		if start == -1 {
			break
		}
		end := strings.Index(result[start+1:], "`")
		if end == -1 {
			break
		}
		end += start + 1
		code := result[start+1 : end]
		result = result[:start] + "<code>" + code + "</code>" + result[end+1:]
	}
	
	// Links: [text](url)
	for strings.Contains(result, "[") && strings.Contains(result, "](") {
		start := strings.Index(result, "[")
		mid := strings.Index(result[start:], "](")
		if mid == -1 {
			break
		}
		mid += start
		end := strings.Index(result[mid+2:], ")")
		if end == -1 {
			break
		}
		end += mid + 2
		linkText := result[start+1 : mid]
		linkURL := result[mid+2 : end]
		result = result[:start] + fmt.Sprintf(`<a href="%s">%s</a>`, linkURL, linkText) + result[end+1:]
	}
	
	return result
}

func servePresentation(w http.ResponseWriter, r *http.Request) {
	// Get the directory of the server
	dir, err := os.Getwd()
	if err != nil {
		http.Error(w, "Failed to get working directory", http.StatusInternalServerError)
		return
	}
	
	mdFile := filepath.Join(dir, *markdown)
	
	// Check if file exists
	if _, err := os.Stat(mdFile); os.IsNotExist(err) {
		http.Error(w, fmt.Sprintf("Markdown file not found: %s", mdFile), http.StatusNotFound)
		return
	}
	
	// Convert markdown to HTML
	htmlContent, err := convertMarkdownToHTML(mdFile)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to convert markdown: %v", err), http.StatusInternalServerError)
		return
	}
	
	// Parse template
	tmpl, err := template.New("presentation").Parse(htmlTemplate)
	if err != nil {
		http.Error(w, "Failed to parse template", http.StatusInternalServerError)
		return
	}
	
	// Execute template
	data := struct {
		Content template.HTML
	}{
		Content: template.HTML(htmlContent),
	}
	
	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "Failed to execute template", http.StatusInternalServerError)
		return
	}
}

func checkMarpCLI() bool {
	cmd := exec.Command("marp", "--version")
	return cmd.Run() == nil
}

func main() {
	flag.Parse()
	
	// Check if Marp CLI is available (optional)
	if checkMarpCLI() {
		log.Println("Marp CLI detected - you can also use: marp slides.md --html")
	} else {
		log.Println("Marp CLI not found - using built-in converter")
		log.Println("Install with: npm install -g @marp-team/marp-cli")
	}
	
	http.HandleFunc("/", servePresentation)
	
	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Starting server on http://localhost%s", addr)
	log.Printf("Serving presentation from: %s", *markdown)
	
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

