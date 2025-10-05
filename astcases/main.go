package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func main() {
	fmt.Println("🔍 Shell AST REPL")
	fmt.Println("Type a shell command or script line and press Enter.")
	fmt.Printf("Type 'exit' or Ctrl+D to quit.\n\n")

	parser := syntax.NewParser()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println()
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" {
			break
		}

		file, err := parser.Parse(strings.NewReader(line), "")
		if err != nil {
			fmt.Printf("❌ Parse error: %v\n\n", err)
			continue
		}

		fmt.Println("=== AST ===")
		syntax.DebugPrint(os.Stdout, file)
		fmt.Println()
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Input error:", err)
	}
}
