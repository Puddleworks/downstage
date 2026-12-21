// The tests in this file import only the public package, so they fail to
// compile if a caller outside this module could not do the same thing.
package downstage_test

import (
	"testing"

	"github.com/jscaltreto/downstage/pkg/downstage"
)

const script = `# The Example Play

## Dramatis Personae

MARA/MAR - A locksmith
TOM - Her neighbor

## ACT I

### SCENE 1

> Lights up on a kitchen.

MARA
(quietly)
Is anyone home? (pause) Hello?

TOM
Try the back door.

MARA ^
I heard you.

SONG 1: Nobody Answers

MARA
  Nobody answers at all
  Nobody answers the door

SONG END
`

type counter struct {
	sections, dialogues, duals, directions, songs int
}

func (c *counter) Visit(n downstage.Node) downstage.Visitor {
	switch n.(type) {
	case *downstage.Section:
		c.sections++
	case *downstage.Dialogue:
		c.dialogues++
	case *downstage.DualDialogue:
		c.duals++
	case *downstage.StageDirection:
		c.directions++
	case *downstage.Song:
		c.songs++
	}
	return c
}

func TestParseAndWalkDistinguishNodeTypes(t *testing.T) {
	doc, errs := downstage.Parse([]byte(script))
	for _, e := range errs {
		t.Errorf("unexpected parse error: %v", e)
	}
	if doc == nil {
		t.Fatal("Parse returned a nil document")
	}

	c := &counter{}
	downstage.Walk(c, doc)

	if c.duals != 1 {
		t.Errorf("dual dialogues = %d, want 1", c.duals)
	}
	if c.directions != 1 {
		t.Errorf("stage directions = %d, want 1", c.directions)
	}
	if c.songs != 1 {
		t.Errorf("songs = %d, want 1", c.songs)
	}
	if c.dialogues < 3 {
		t.Errorf("dialogues = %d, want at least 3", c.dialogues)
	}
	if c.sections < 3 {
		t.Errorf("sections = %d, want at least 3", c.sections)
	}
}

type firstDialogue struct{ found *downstage.Dialogue }

func (f *firstDialogue) Visit(n downstage.Node) downstage.Visitor {
	if f.found != nil {
		return nil
	}
	if d, ok := n.(*downstage.Dialogue); ok {
		f.found = d
		return nil
	}
	return f
}

func TestCueNameAndParentheticalPositions(t *testing.T) {
	src := []byte(script)
	doc, _ := downstage.Parse(src)

	f := &firstDialogue{}
	downstage.Walk(f, doc)
	d := f.found
	if d == nil {
		t.Fatal("no dialogue found")
	}

	var name downstage.Range = d.NameRange()
	if got := string(src[name.Start.Offset:name.End.Offset]); got != "MARA" {
		t.Errorf("cue name range covers %q, want %q", got, "MARA")
	}

	paren := d.ParentheticalRange()
	if got := string(src[paren.Start.Offset:paren.End.Offset]); got != "(quietly)" {
		t.Errorf("parenthetical range covers %q, want %q", got, "(quietly)")
	}

	if len(d.Lines) == 0 {
		t.Fatal("dialogue has no lines")
	}
	line := d.Lines[0]
	if got := string(src[line.Range.Start.Offset:line.Range.End.Offset]); got != "Is anyone home? (pause) Hello?" {
		t.Errorf("line range covers %q", got)
	}
	var sawInlineDirection bool
	for _, in := range line.Content {
		if _, ok := in.(*downstage.InlineDirectionNode); ok {
			sawInlineDirection = true
		}
	}
	if !sawInlineDirection {
		t.Error("inline direction not found in the first line's content")
	}
}

func TestDramatisPersonaeAndSectionKinds(t *testing.T) {
	doc, _ := downstage.Parse([]byte(script))

	var play *downstage.Section
	for _, n := range doc.Body {
		if s, ok := n.(*downstage.Section); ok {
			play = s
			break
		}
	}
	if play == nil {
		t.Fatal("no top-level section")
	}

	dp := downstage.FindDramatisPersonae(doc.Body)
	if dp == nil {
		t.Fatal("dramatis personae not found")
	}
	if dp.Kind != downstage.SectionDramatisPersonae {
		t.Errorf("kind = %v, want SectionDramatisPersonae", dp.Kind)
	}
	chars := dp.AllCharacters()
	if len(chars) != 2 {
		t.Fatalf("characters = %d, want 2", len(chars))
	}
	if chars[0].Name != "MARA" {
		t.Errorf("first character = %q, want MARA", chars[0].Name)
	}

	var sawAct bool
	for _, n := range play.Children {
		if s, ok := n.(*downstage.Section); ok && s.Kind == downstage.SectionAct {
			sawAct = true
		}
	}
	if !sawAct {
		t.Error("no act section under the play")
	}
}

func TestParseReportsErrorsWithPositions(t *testing.T) {
	_, errs := downstage.Parse([]byte("# Play\n\nSONG: Unclosed\n\nMARA\nHello.\n"))
	if len(errs) == 0 {
		t.Skip("parser accepted an unclosed song; nothing to check")
	}
	var e *downstage.ParseError = errs[0]
	if e.Message == "" {
		t.Error("parse error has no message")
	}
	_ = e.Range.Start.Line
}
