package emitter

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/mdsclang/mdsc/internal/parser"
)

// Emit renders a Document AST into deterministic Markdown.
func Emit(doc *parser.Document) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(doc.Title)
	b.WriteString("\n")

	sections := collectSections(doc.Nodes, 2)
	emitNodes(&b, doc.Nodes, 2, sections)
	return b.String()
}

type tocEntry struct {
	Level int
	Title string
	Slug  string
}

func collectSections(nodes []parser.Node, level int) []tocEntry {
	var out []tocEntry
	for _, n := range nodes {
		if sec, ok := n.(*parser.SectionNode); ok {
			out = append(out, tocEntry{
				Level: level,
				Title: sec.Title,
				Slug:  slugify(sec.Title),
			})
			out = append(out, collectSections(sec.Nodes, level+1)...)
		}
	}
	return out
}

func emitNodes(b *strings.Builder, nodes []parser.Node, level int, toc []tocEntry) {
	for _, n := range nodes {
		switch node := n.(type) {
		case *parser.BadgesNode:
			b.WriteString("\n")
			for i, bg := range node.Items {
				if i > 0 {
					b.WriteString(" ")
				}
				b.WriteString(renderBadge(bg))
			}
			b.WriteString("\n")

		case *parser.TocNode:
			if node.Auto && len(toc) > 0 {
				b.WriteString("\n## Table of Contents\n\n")
				for _, e := range toc {
					indent := strings.Repeat("  ", e.Level-2)
					fmt.Fprintf(b, "%s- [%s](#%s)\n", indent, e.Title, e.Slug)
				}
			}

		case *parser.ProseNode:
			b.WriteString("\n")
			for _, line := range node.Lines {
				b.WriteString(line)
				b.WriteString("\n")
			}

		case *parser.CodeNode:
			b.WriteString("\n```")
			b.WriteString(node.Lang)
			b.WriteString("\n")
			for _, line := range node.Lines {
				b.WriteString(line)
				b.WriteString("\n")
			}
			b.WriteString("```\n")

		case *parser.TableNode:
			b.WriteString("\n")
			emitTable(b, node)

		case *parser.DetailsNode:
			fmt.Fprintf(b, "\n<details>\n<summary>%s</summary>\n", node.Summary)
			emitNodes(b, node.Nodes, level, toc)
			b.WriteString("\n</details>\n")

		case *parser.SectionNode:
			hashes := strings.Repeat("#", level)
			fmt.Fprintf(b, "\n%s %s\n", hashes, node.Title)
			emitNodes(b, node.Nodes, level+1, toc)
		}
	}
}

func emitTable(b *strings.Builder, t *parser.TableNode) {
	cols := len(t.Headers)
	widths := make([]int, cols)
	headers := make([]string, cols)
	for i, h := range t.Headers {
		esc := escapeCell(h)
		headers[i] = esc
		if len(esc) > widths[i] {
			widths[i] = len(esc)
		}
	}

	rows := make([][]string, len(t.Rows))
	for r, row := range t.Rows {
		out := make([]string, cols)
		for c := 0; c < cols; c++ {
			val := ""
			if c < len(row) {
				val = escapeCell(row[c])
			}
			out[c] = val
			if len(val) > widths[c] {
				widths[c] = len(val)
			}
		}
		rows[r] = out
	}

	writeRow := func(cells []string) {
		b.WriteString("|")
		for i, c := range cells {
			fmt.Fprintf(b, " %-*s |", widths[i], c)
		}
		b.WriteString("\n")
	}

	writeRow(headers)
	b.WriteString("|")
	for _, w := range widths {
		b.WriteString(" ")
		b.WriteString(strings.Repeat("-", max(w, 3)))
		b.WriteString(" |")
	}
	b.WriteString("\n")
	for _, r := range rows {
		writeRow(r)
	}
}

func renderBadge(bg parser.Badge) string {
	switch bg.Kind {
	case "pypi":
		return fmt.Sprintf("[![PyPI](https://img.shields.io/pypi/v/%s)](https://pypi.org/project/%s/)", bg.Arg, bg.Arg)
	case "license":
		return fmt.Sprintf("[![License](https://img.shields.io/badge/license-%s-blue.svg)](LICENSE)", bg.Arg)
	case "github_release":
		return fmt.Sprintf("[![Release](https://img.shields.io/github/v/release/%s)](https://github.com/%s/releases)", bg.Arg, bg.Arg)
	default:
		return fmt.Sprintf("![%s](%s)", bg.Kind, bg.Arg)
	}
}

func escapeCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}

func slugify(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if (r == ' ' || r == '-') && !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
