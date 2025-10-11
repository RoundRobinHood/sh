package sh_test

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/RoundRobinHood/sh"
)

type MiniGrep struct{}

func (MiniGrep) Identifier() string { return "grep" }

func (MiniGrep) Run(ctx sh.CommandContext) int {
	fs := flag.NewFlagSet("grep", flag.ContinueOnError)
	ignoreCase := fs.Bool("i", false, "ignore case")
	invert := fs.Bool("v", false, "invert match")
	useRegex := fs.Bool("E", false, "use regex matching")
	fs.SetOutput(ctx.Stderr)
	err := fs.Parse(ctx.Args[1:])
	if err != nil {
		fmt.Fprintln(ctx.Stderr, err)
	}

	// after parsing, remaining args are patterns
	if fs.NArg() < 1 {
		fmt.Fprintln(ctx.Stderr, "usage: grep [-i] [-v] [-E] PATTERN")
		return 1
	}
	pattern := fs.Arg(0)

	var matchFunc func(string) bool
	if *useRegex {
		flags := ""
		if *ignoreCase {
			flags = "(?i)"
		}
		re, err := regexp.Compile(flags + pattern)
		if err != nil {
			fmt.Fprintln(ctx.Stderr, "invalid regex:", err)
			return 1
		}
		matchFunc = func(line string) bool { return re.MatchString(line) }
	} else {
		if *ignoreCase {
			pattern = strings.ToLower(pattern)
			matchFunc = func(line string) bool { return strings.Contains(strings.ToLower(line), pattern) }
		} else {
			matchFunc = func(line string) bool { return strings.Contains(line, pattern) }
		}
	}

	scanner := bufio.NewScanner(ctx.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		matched := matchFunc(line)
		if *invert {
			matched = !matched
		}
		if matched {
			fmt.Fprintln(ctx.Stdout, line)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(ctx.Stderr, "error:", err)
		return 1
	}

	return 0
}

type ErrorCmd struct{}

func (ErrorCmd) Identifier() string { return "error" }

func (ErrorCmd) Run(ctx sh.CommandContext) int {
	fmt.Fprint(ctx.Stderr, strings.Join(ctx.Args[1:], " "))
	return 1
}

func TestLogicCmds(t *testing.T) {
	ctx := context.Background()

	fs := &MemFS{
		Files: map[string]sh.FileInfo{
			"/":       {Type: sh.FileDir, Executable: true},
			"/home":   {Type: sh.FileDir, Executable: true},
			"/home/x": {Type: sh.FileDir, Executable: true},
			"/tmp":    {Type: sh.FileDir, Executable: true},
			"/file":   {Type: sh.FileRegular},
		},
	}

	var stdout, stderr bytes.Buffer

	runner := &sh.Runner{
		Env: map[string]string{
			"PWD":  "/",
			"HOME": "/home/x",
		},
		FS:       fs,
		Stdin:    strings.NewReader(""),
		Stdout:   &stdout,
		Stderr:   &stderr,
		Commands: []sh.Command{ErrorCmd{}, Echo{}},
	}

	tests := []struct {
		cmd           string
		wantOut       string
		wantErrStr    string
		wantErrResult bool
	}{
		{
			"error what && echo hi",
			"",
			"what",
			true,
		},
		{
			"echo hi && echo there",
			"hi\nthere\n",
			"",
			false,
		},
		{
			"error what || echo hi",
			"",
			"what",
			false,
		},
		{
			"echo hi || error what",
			"hi\n",
			"",
			false,
		},
		{
			"cd ~ && echo $PWD",
			"/home/x\n",
			"",
			false,
		},
		{
			"cd /nonexistent || echo does not exist",
			"does not exist\n",
			"cd: couldn't stat: file not found: /nonexistent",
			false,
		},
	}

	for _, tt := range tests {
		stdout.Reset()
		stderr.Reset()

		input := strings.NewReader(tt.cmd)
		err := runner.RunText(ctx, input)

		if tt.wantErrResult {
			if err == nil {
				t.Errorf("cmd %q: expected error result, got none", tt.cmd)
			}
		}
		if !strings.Contains(stderr.String(), tt.wantErrStr) {
			t.Errorf("cmd %q: wrong error: want %q, got %q", tt.cmd, tt.wantErrStr, stderr.String())
		}

		if !strings.Contains(stdout.String(), tt.wantOut) {
			t.Errorf("cmd %q: wrong output: want %q, got %q", tt.cmd, tt.wantOut, stdout.String())
		}
	}
}

func TestPipes(t *testing.T) {
	ctx := context.Background()

	fs := &MemFS{
		Files: map[string]sh.FileInfo{
			"/":       {Type: sh.FileDir, Executable: true},
			"/home":   {Type: sh.FileDir, Executable: true},
			"/home/x": {Type: sh.FileDir, Executable: true},
			"/tmp":    {Type: sh.FileDir, Executable: true},
			"/file":   {Type: sh.FileRegular},
		},
	}

	var stdout, stderr bytes.Buffer

	runner := &sh.Runner{
		Env: map[string]string{
			"PWD":  "/",
			"HOME": "/home/x",
		},
		FS:       fs,
		Stdin:    strings.NewReader(""),
		Stdout:   &stdout,
		Stderr:   &stderr,
		Commands: []sh.Command{ErrorCmd{}, Echo{}, Cat{}, MiniGrep{}},
	}

	tests := []struct {
		cmd           string
		stdin         string
		wantOut       string
		wantErrStr    string
		wantErrResult bool
	}{
		{
			"echo hi | cat",
			"",
			"hi\n",
			"",
			false,
		},
		{
			"echo $'hi\nthere' | grep there",
			"",
			"there\n",
			"",
			false,
		},
		{
			"error eish | cat",
			"",
			"",
			"eish",
			false,
		},
		{
			"echo hi | error what || echo cmd failed",
			"",
			"cmd failed\n",
			"what",
			false,
		},
		{
			"echo hi | error no",
			"",
			"",
			"no",
			true,
		},
		{
			"echo $'one\ntwo\nthree' | grep two | grep o",
			"",
			"two\n",
			"",
			false,
		},
		{
			"echo hi | error fail && echo should-not-run",
			"",
			"",
			"fail",
			true,
		},
		{
			"echo hi | cat || echo fail",
			"",
			"hi\n",
			"",
			false,
		},
		{
			"echo nothing | grep nope | cat",
			"",
			"",
			"",
			false,
		},
	}

	for _, tt := range tests {
		stdout.Reset()
		stderr.Reset()

		runner.Stdin = strings.NewReader(tt.stdin)
		input := strings.NewReader(tt.cmd)

		err := runner.RunText(ctx, input)

		if tt.wantErrResult {
			if err == nil {
				t.Errorf("cmd %q: expected error result, got none", tt.cmd)
			}
		}
		if stderr.String() != tt.wantErrStr {
			t.Errorf("cmd %q: wrong error: want %q, got %q", tt.cmd, tt.wantErrStr, stderr.String())
		}

		if stdout.String() != tt.wantOut {
			t.Errorf("cmd %q: wrong output: want %q, got %q", tt.cmd, tt.wantOut, stdout.String())
		}
	}
}
