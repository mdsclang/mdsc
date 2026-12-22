package compiler

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/mdsclang/mdsc/internal/emitter"
	"github.com/mdsclang/mdsc/internal/parser"
)

// CompileFile reads an .mds file, resolves includes, and returns deterministic Markdown.
func CompileFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	seen := map[string]bool{abs: true}
	doc, err := loadAndParse(abs, seen)
	if err != nil {
		return "", err
	}
	return emitter.Emit(doc), nil
}

func loadAndParse(absPath string, seen map[string]bool) (*parser.Document, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", absPath, err)
	}
	doc, err := parser.Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", absPath, err)
	}
	baseDir := filepath.Dir(absPath)
	doc.Nodes, err = resolveIncludes(doc.Nodes, baseDir, seen)
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func resolveIncludes(nodes []parser.Node, baseDir string, seen map[string]bool) ([]parser.Node, error) {
	var out []parser.Node
	for _, n := range nodes {
		switch node := n.(type) {
		case *parser.IncludeNode:
			incPath := filepath.Clean(filepath.Join(baseDir, node.Path))
			absInc, err := filepath.Abs(incPath)
			if err != nil {
				return nil, err
			}
			if seen[absInc] {
				return nil, fmt.Errorf("cyclic include detected: %s", node.Path)
			}
			seen[absInc] = true
			incDoc, err := loadAndParse(absInc, seen)
			delete(seen, absInc)
			if err != nil {
				return nil, err
			}
			out = append(out, incDoc.Nodes...)
		case *parser.SectionNode:
			children, err := resolveIncludes(node.Nodes, baseDir, seen)
			if err != nil {
				return nil, err
			}
			node.Nodes = children
			out = append(out, node)
		case *parser.DetailsNode:
			children, err := resolveIncludes(node.Nodes, baseDir, seen)
			if err != nil {
				return nil, err
			}
			node.Nodes = children
			out = append(out, node)
		default:
			out = append(out, n)
		}
	}
	return out, nil
}
