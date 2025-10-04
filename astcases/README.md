# AST Cases

This package collects representative shell snippets and their parsed ASTs
(using [`mvdan.cc/sh/v3/syntax`](https://pkg.go.dev/mvdan.cc/sh/v3/syntax)).

Run `go test -v ./sh/astcases` to print all parsed structures.
Add or edit cases freely to document how specific grammar features are represented.

A simple parser REPL is also available by just running `go run ./sh/main.go` to type commands and see their file ASTs
