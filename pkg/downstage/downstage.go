// Package downstage is the public Go API for reading Downstage (.ds) scripts.
//
// It exposes the same parser and syntax tree that the downstage command, the
// language server and the renderers use, so other programs can read a script
// without shelling out to the CLI or reimplementing the format.
//
//	doc, errs := downstage.Parse(src)
//	downstage.Walk(visitor, doc)
//
// Every name here is an alias for a type or function in this module's internal
// packages. The tree is the parser's own: nodes carry their source Range, and
// positions that are not struct fields are reached through methods, such as
// (*Dialogue).NameRange and (*Dialogue).ParentheticalRange.
//
// Node types are told apart with a type switch. Block nodes are pointers
// (*Section, *Dialogue, *Song, ...), as are inline nodes (*TextNode, ...).
package downstage

import (
	"github.com/jscaltreto/downstage/internal/ast"
	"github.com/jscaltreto/downstage/internal/parser"
	"github.com/jscaltreto/downstage/internal/token"
)

// Parse reads Downstage source and returns its document tree along with any
// non-fatal parse errors. A tree is returned even when there are errors.
func Parse(src []byte) (*Document, []*ParseError) {
	return parser.Parse(src)
}

// Walk traverses the tree depth-first, calling v.Visit for each node. If
// Visit returns nil, Walk does not descend into that node's children.
func Walk(v Visitor, node Node) {
	ast.Walk(v, node)
}

// FindDramatisPersonae returns the character-list section among the given
// top-level nodes, or nil if there is none.
func FindDramatisPersonae(body []Node) *Section {
	return ast.FindDramatisPersonae(body)
}

// ParseError is a non-fatal parse error with its source location.
type ParseError = parser.ParseError

// Parse error codes that callers may match on.
const (
	ErrCodeDPUnicodeDash     = parser.ErrCodeDPUnicodeDash
	ErrCodeDPStandaloneAlias = parser.ErrCodeDPStandaloneAlias
)

// Source positions. Line and Column are 0-based; Offset is a byte offset.
type (
	Position = token.Position
	Range    = token.Range
)

// Tree interfaces.
type (
	// Node is any block-level node. Its concrete type is one of the block
	// node types below.
	Node = ast.Node
	// Inline is any inline node inside dialogue, directions or prose.
	Inline = ast.Inline
	// Visitor is implemented by callers of Walk.
	Visitor = ast.Visitor
)

// Document structure.
type (
	Document  = ast.Document
	TitlePage = ast.TitlePage
	KeyValue  = ast.KeyValue

	Section         = ast.Section
	SectionKind     = ast.SectionKind
	SectionLine     = ast.SectionLine
	SectionItem     = ast.SectionItem
	SectionItemKind = ast.SectionItemKind

	Character      = ast.Character
	CharacterGroup = ast.CharacterGroup
)

// Section kinds.
const (
	SectionGeneric          = ast.SectionGeneric
	SectionAct              = ast.SectionAct
	SectionScene            = ast.SectionScene
	SectionDramatisPersonae = ast.SectionDramatisPersonae
)

// Section item kinds.
const (
	SectionItemNode = ast.SectionItemNode
	SectionItemLine = ast.SectionItemLine
)

// Block nodes.
type (
	Dialogue       = ast.Dialogue
	DualDialogue   = ast.DualDialogue
	DialogueLine   = ast.DialogueLine
	StageDirection = ast.StageDirection
	Callout        = ast.Callout
	Song           = ast.Song
	VerseBlock     = ast.VerseBlock
	VerseLine      = ast.VerseLine
	Comment        = ast.Comment
	PageBreak      = ast.PageBreak
)

// Inline nodes.
type (
	TextNode            = ast.TextNode
	BoldNode            = ast.BoldNode
	ItalicNode          = ast.ItalicNode
	BoldItalicNode      = ast.BoldItalicNode
	UnderlineNode       = ast.UnderlineNode
	StrikethroughNode   = ast.StrikethroughNode
	InlineDirectionNode = ast.InlineDirectionNode
)
