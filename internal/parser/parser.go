package parser

import (
	"fmt"
	"strings"
)

// Parse parses .mds source text into a Document AST.
func Parse(src string) (*Document, error) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	p := &parser{lines: lines, pos: 0}
	return p.parseDocument()
}

type parser struct {
	lines []string
	pos   int
}

func (p *parser) eof() bool {
	return p.pos >= len(p.lines)
}

func (p *parser) peek() string {
	if p.eof() {
		return ""
	}
	return p.lines[p.pos]
}

func (p *parser) skipEmptyAndComments() {
	for !p.eof() {
		t := strings.TrimSpace(p.peek())
		if t == "" || strings.HasPrefix(t, "//") {
			p.pos++
			continue
		}
		break
	}
}

func (p *parser) parseDocument() (*Document, error) {
	p.skipEmptyAndComments()
	if p.eof() {
		return nil, fmt.Errorf("empty document")
	}

	line := strings.TrimSpace(p.peek())
	if !strings.HasPrefix(line, "doc ") || !strings.HasSuffix(line, "{") {
		return nil, fmt.Errorf("line %d: expected `doc \"Title\" {`, got %q", p.pos+1, line)
	}
	title := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "doc "), "{"))
	title = unquote(title)
	p.pos++

	nodes, err := p.parseBlockNodes()
	if err != nil {
		return nil, err
	}
	return &Document{Title: title, Nodes: nodes}, nil
}

func (p *parser) parseBlockNodes() ([]Node, error) {
	var nodes []Node
	for {
		p.skipEmptyAndComments()
		if p.eof() {
			return nil, fmt.Errorf("unexpected EOF, expected `}`")
		}
		raw := p.peek()
		line := strings.TrimSpace(raw)

		if line == "}" {
			p.pos++
			return nodes, nil
		}

		switch {
		case strings.HasPrefix(line, "section ") && strings.HasSuffix(line, "{"):
			title := unquote(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "section "), "{")))
			p.pos++
			children, err := p.parseBlockNodes()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, &SectionNode{Title: title, Nodes: children})

		case strings.HasPrefix(line, "details ") && strings.HasSuffix(line, "{"):
			summary := unquote(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "details "), "{")))
			p.pos++
			children, err := p.parseBlockNodes()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, &DetailsNode{Summary: summary, Nodes: children})

		case strings.HasPrefix(line, "code ") && strings.HasSuffix(line, "{"):
			lang := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "code "), "{"))
			p.pos++
			codeLines, err := p.parseRawBlock()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, &CodeNode{Lang: lang, Lines: codeLines})

		case strings.HasPrefix(line, "table ") && strings.HasSuffix(line, "{"):
			headerStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "table "), "{"))
			headers, err := parseStringList(headerStr)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", p.pos+1, err)
			}
			p.pos++
			rows, err := p.parseTableRows()
			if err != nil {
				return nil, err
			}
			nodes = append(nodes, &TableNode{Headers: headers, Rows: rows})

		case strings.HasPrefix(line, "badges "):
			spec := strings.TrimSpace(strings.TrimPrefix(line, "badges "))
			badges, err := parseBadges(spec)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", p.pos+1, err)
			}
			p.pos++
			nodes = append(nodes, &BadgesNode{Items: badges})

		case strings.HasPrefix(line, "toc"):
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[1]) != "auto" {
				return nil, fmt.Errorf("line %d: expected `toc = auto`, got %q", p.pos+1, line)
			}
			p.pos++
			nodes = append(nodes, &TocNode{Auto: true})

		case strings.HasPrefix(line, "include "):
			inc := unquote(strings.TrimSpace(strings.TrimPrefix(line, "include ")))
			p.pos++
			nodes = append(nodes, &IncludeNode{Path: inc})

		case strings.HasPrefix(line, "|"):
			var proseLines []string
			for !p.eof() {
				cur := strings.TrimSpace(p.peek())
				if !strings.HasPrefix(cur, "|") {
					break
				}
				proseLines = append(proseLines, strings.TrimPrefix(strings.TrimPrefix(cur, "|"), " "))
				p.pos++
			}
			nodes = append(nodes, &ProseNode{Lines: proseLines})

		default:
			return nil, fmt.Errorf("line %d: unexpected syntax %q", p.pos+1, line)
		}
	}
}

func (p *parser) parseRawBlock() ([]string, error) {
	var out []string
	minIndent := -1
	for {
		if p.eof() {
			return nil, fmt.Errorf("unexpected EOF inside code block")
		}
		raw := p.peek()
		if strings.TrimSpace(raw) == "}" {
			p.pos++
			break
		}
		if strings.TrimSpace(raw) != "" {
			indent := countLeadingSpaces(raw)
			if minIndent == -1 || indent < minIndent {
				minIndent = indent
			}
		}
		out = append(out, raw)
		p.pos++
	}
	if minIndent > 0 {
		for i, l := range out {
			if len(l) >= minIndent {
				out[i] = l[minIndent:]
			} else {
				out[i] = ""
			}
		}
	}
	return out, nil
}

func (p *parser) parseTableRows() ([][]string, error) {
	var rows [][]string
	for {
		p.skipEmptyAndComments()
		if p.eof() {
			return nil, fmt.Errorf("unexpected EOF inside table")
		}
		line := strings.TrimSpace(p.peek())
		if line == "}" {
			p.pos++
			return rows, nil
		}
		if !strings.HasPrefix(line, "row ") {
			return nil, fmt.Errorf("line %d: expected `row ...`, got %q", p.pos+1, line)
		}
		rowStr := strings.TrimSpace(strings.TrimPrefix(line, "row "))
		cols := splitCSVQuoted(rowStr)
		for i := range cols {
			cols[i] = unquote(strings.TrimSpace(cols[i]))
		}
		rows = append(rows, cols)
		p.pos++
	}
}

func parseStringList(s string) ([]string, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return nil, fmt.Errorf("expected [...] list, got %q", s)
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return nil, nil
	}
	parts := splitCSVQuoted(inner)
	for i := range parts {
		parts[i] = unquote(strings.TrimSpace(parts[i]))
	}
	return parts, nil
}

func parseBadges(s string) ([]Badge, error) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		return nil, fmt.Errorf("expected badges [...], got %q", s)
	}
	inner := strings.TrimSpace(s[1 : len(s)-1])
	if inner == "" {
		return nil, nil
	}
	parts := splitCSVQuoted(inner)
	var badges []Badge
	for _, part := range parts {
		part = strings.TrimSpace(part)
		open := strings.IndexByte(part, '(')
		close := strings.LastIndexByte(part, ')')
		if open <= 0 || close != len(part)-1 {
			return nil, fmt.Errorf("invalid badge expression %q", part)
		}
		kind := strings.TrimSpace(part[:open])
		arg := unquote(strings.TrimSpace(part[open+1 : close]))
		badges = append(badges, Badge{Kind: kind, Arg: arg})
	}
	return badges, nil
}

func splitCSVQuoted(s string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	escaped := false
	for _, r := range s {
		switch {
		case escaped:
			cur.WriteRune(r)
			escaped = false
		case r == '\\' && inQuote:
			cur.WriteRune(r)
			escaped = true
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case r == ',' && !inQuote:
			parts = append(parts, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		inner := s[1 : len(s)-1]
		inner = strings.ReplaceAll(inner, `\"`, `"`)
		inner = strings.ReplaceAll(inner, `\\`, `\`)
		return inner
	}
	return s
}

func countLeadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		if r == ' ' {
			n++
		} else {
			break
		}
	}
	return n
}
