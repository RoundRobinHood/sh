package astcases

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"mvdan.cc/sh/v3/syntax"
)

type Case struct {
	Name string
	Src  string
}

// Gather all test categories.
func All() []Case {
	all := []Case{}
	categories := [][]Case{Simple, IO, Control, Compound}
	for _, cat := range categories {
		all = append(all, cat...)
	}
	return all
}

// A simple test that parses and dumps each case’s AST.
func TestDumpASTs(t *testing.T) {
	parser := syntax.NewParser()

	for _, c := range All() {
		file, err := parser.Parse(strings.NewReader(c.Src), "")
		if err != nil {
			t.Fatalf("%s: parse failed: %v", c.Name, err)
		}
		fmt.Printf("=== %s ===\n$ %s\n\n", c.Name, c.Src)
		syntax.DebugPrint(os.Stdout, file)
		fmt.Println()
	}
}
