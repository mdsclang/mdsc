package parser

// Document is the root node of an .mds file.
type Document struct {
	Title string
	Nodes []Node
}

// Node is implemented by all AST nodes inside a doc or section.
type Node interface {
	node()
}

type BadgesNode struct {
	Items []Badge
}

type Badge struct {
	Kind string
	Arg  string
}

type TocNode struct {
	Auto bool
}

type SectionNode struct {
	Title string
	Nodes []Node
}

type ProseNode struct {
	Lines []string
}

type CodeNode struct {
	Lang  string
	Lines []string
}

type TableNode struct {
	Headers []string
	Rows    [][]string
}

type DetailsNode struct {
	Summary string
	Nodes   []Node
}

type IncludeNode struct {
	Path string
}

func (*BadgesNode) node()  {}
func (*TocNode) node()     {}
func (*SectionNode) node() {}
func (*ProseNode) node()   {}
func (*CodeNode) node()    {}
func (*TableNode) node()   {}
func (*DetailsNode) node() {}
func (*IncludeNode) node() {}
