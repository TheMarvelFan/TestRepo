package markdown

import (
	"fmt"
	"strings"
)

func Render(markdown string) string {
	var html strings.Builder
	listOpen := false

	for _, line := range strings.Split(markdown, "\n") {
		// Heading
		if strings.HasPrefix(line, "#") {
			level := 0

			for level < len(line) && line[level] == '#' {
				level++
			}

			if level <= 6 && level < len(line) && line[level] == ' ' {
				if listOpen {
					html.WriteString("</ul>")
					listOpen = false
				}

				content := formatInline(line[level+1:])
				html.WriteString(fmt.Sprintf("<h%d>%s</h%d>", level, content, level))
				continue
			}
		}

		// Unordered list
		if strings.HasPrefix(line, "* ") {
			if !listOpen {
				html.WriteString("<ul>")
				listOpen = true
			}

			html.WriteString("<li>" + formatInline(line[2:]) + "</li>")
			continue
		}

		// Close list if necessary
		if listOpen {
			html.WriteString("</ul>")
			listOpen = false
		}

		// Paragraph
		html.WriteString("<p>" + formatInline(line) + "</p>")
	}

	if listOpen {
		html.WriteString("</ul>")
	}

	return html.String()
}

func formatInline(text string) string {
	var html strings.Builder

	for i := 0; i < len(text); {
		if strings.HasPrefix(text[i:], "__") {
			if end := strings.Index(text[i+2:], "__"); end >= 0 {
				html.WriteString("<strong>")
				html.WriteString(text[i+2 : i+2+end])
				html.WriteString("</strong>")
				i += end + 4
				continue
			}
		}

		if text[i] == '_' {
			if end := strings.IndexByte(text[i+1:], '_'); end >= 0 {
				html.WriteString("<em>")
				html.WriteString(text[i+1 : i+1+end])
				html.WriteString("</em>")
				i += end + 2
				continue
			}
		}

		html.WriteByte(text[i])
		i++
	}

	return html.String()
}