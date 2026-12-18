package main

import (
	"fmt"
	"strings"
)

func escapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}

func renderInline(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '`' {
			end := strings.IndexByte(s[i+1:], '`')
			if end >= 0 {
				out.WriteString("<code>")
				out.WriteString(escapeHTML(s[i+1 : i+1+end]))
				out.WriteString("</code>")
				i += end + 2
				continue
			}
		}
		if i+1 < len(s) && s[i] == '*' && s[i+1] == '*' {
			end := strings.Index(s[i+2:], "**")
			if end >= 0 {
				out.WriteString("<strong>")
				out.WriteString(renderInline(s[i+2 : i+2+end]))
				out.WriteString("</strong>")
				i += end + 4
				continue
			}
		}
		if s[i] == '*' {
			end := strings.IndexByte(s[i+1:], '*')
			if end >= 0 {
				out.WriteString("<em>")
				out.WriteString(renderInline(s[i+1 : i+1+end]))
				out.WriteString("</em>")
				i += end + 2
				continue
			}
		}
		if s[i] == '[' {
			closeB := strings.IndexByte(s[i+1:], ']')
			if closeB >= 0 {
				after := i + 1 + closeB + 1
				if after < len(s) && s[after] == '(' {
					closeP := strings.IndexByte(s[after+1:], ')')
					if closeP >= 0 {
						label := s[i+1 : i+1+closeB]
						href := s[after+1 : after+1+closeP]
						out.WriteString(`<a href="`)
						out.WriteString(escapeHTML(href))
						out.WriteString(`">`)
						out.WriteString(renderInline(label))
						out.WriteString(`</a>`)
						i = after + 1 + closeP + 1
						continue
					}
				}
			}
		}
		out.WriteString(escapeHTML(s[i : i+1]))
		i++
	}
	return out.String()
}

func MarkdownToHTML(md string) string {
	lines := strings.Split(md, "\n")
	var out strings.Builder
	inCode := false
	inList := false

	closeList := func() {
		if inList {
			out.WriteString("</ul>\n")
			inList = false
		}
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			closeList()
			if !inCode {
				lang := strings.TrimSpace(line[3:])
				if lang != "" {
					fmt.Fprintf(&out, `<pre><code class="language-%s">`, escapeHTML(lang))
				} else {
					out.WriteString("<pre><code>")
				}
				inCode = true
			} else {
				out.WriteString("</code></pre>\n")
				inCode = false
			}
			continue
		}
		if inCode {
			out.WriteString(escapeHTML(line))
			out.WriteByte('\n')
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			closeList()
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			level := 0
			for level < len(trimmed) && trimmed[level] == '#' {
				level++
			}
			if level <= 6 && level < len(trimmed) && trimmed[level] == ' ' {
				closeList()
				content := renderInline(strings.TrimSpace(trimmed[level+1:]))
				fmt.Fprintf(&out, "<h%d>%s</h%d>\n", level, content, level)
				continue
			}
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			if !inList {
				out.WriteString("<ul>\n")
				inList = true
			}
			fmt.Fprintf(&out, "<li>%s</li>\n", renderInline(strings.TrimSpace(trimmed[2:])))
			continue
		}
		closeList()
		fmt.Fprintf(&out, "<p>%s</p>\n", renderInline(trimmed))
	}
	closeList()
	return out.String()
}

func main() {
	md := "# Title\n\n" +
		"Hello **bold** and *italic* with `a < b` and [Go](https://go.dev).\n\n" +
		"- first item\n" +
		"- second *item*\n\n" +
		"```go\n" +
		"if x < 10 { fmt.Println(x) }\n" +
		"```\n"

	html := MarkdownToHTML(md)
	expected := []string{
		"<h1>Title</h1>",
		"<p>Hello <strong>bold</strong> and <em>italic</em> with <code>a &lt; b</code> and <a href=\"https://go.dev\">Go</a>.</p>",
		"<ul>\n<li>first item</li>\n<li>second <em>item</em></li>\n</ul>",
		`<pre><code class="language-go">if x &lt; 10 { fmt.Println(x) }`,
		"</code></pre>",
	}
	for _, want := range expected {
		if !strings.Contains(html, want) {
			panic(fmt.Sprintf("missing %q in:\n%s", want, html))
		}
	}

	fmt.Println("OK: projects/p012_markdown_html")
}
