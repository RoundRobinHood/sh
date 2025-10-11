package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func ParseStmts(parser *syntax.Parser, text string) ([]*syntax.Stmt, error, bool) {
	rIn, wIn := io.Pipe()

	go func() {
		wIn.Write([]byte(text + "\n"))
		wIn.Close()
	}()

	var ret []*syntax.Stmt
	var incomplete bool

	err := parser.Interactive(rIn, func(s []*syntax.Stmt) bool {
		ret = s
		if parser.Incomplete() {
			incomplete = true
		}

		return false
	})

	return ret, err, incomplete
}

func main() {
	fmt.Println("🔍 Shell AST REPL")
	fmt.Println("Type a shell command or script line and press Enter.")
	fmt.Printf("Type 'exit' or Ctrl+D to quit.\n\n")

	parser := syntax.NewParser()
	scanner := bufio.NewScanner(os.Stdin)

	line := ""

	for {
		if line == "" {
			fmt.Print("$ ")
		}
		if !scanner.Scan() {
			fmt.Println()
			break
		}
		line += strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" {
			break
		}

		stmts, err, incomplete := ParseStmts(parser, line)
		if err != nil {
			if incomplete {
				line += "\n"
				fmt.Printf("> ")
				continue
			}
			fmt.Printf("❌ Parse error: %v\n\n", err)
			continue
		}

		fmt.Println("=== AST ===")
		for _, stmt := range stmts {
			syntax.DebugPrint(os.Stdout, stmt)
		}
		line = ""
		fmt.Println()
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
	}
}
