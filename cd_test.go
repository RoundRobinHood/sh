package sh_test

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/RoundRobinHood/sh"
)

// --- Minimal in-memory FS implementation ---
type MemFS struct {
	Files map[string]sh.FileInfo
}

func (fs *MemFS) Stat(ctx context.Context, path string) (sh.FileInfo, error) {
	if info, ok := fs.Files[path]; ok {
		return info, nil
	}
	return sh.FileInfo{Type: sh.FileNone}, fmt.Errorf("file not found: %s", path)
}

// --- Minimal dummy command to test unknown command handling ---
type DummyCommand struct{}

func (c DummyCommand) Identifier() string { return "echo" }

func (c DummyCommand) Run(ctx sh.CommandContext) int {
	fmt.Fprintln(ctx.Stdout, strings.Join(ctx.Args[1:], " "))
	return 0
}

// --- Test function ---
func TestRunnerCD(t *testing.T) {
	ctx := context.Background()

	// Setup in-memory FS
	fs := &MemFS{
		Files: map[string]sh.FileInfo{
			"/":       {Type: sh.FileDir, Executable: true},
			"/home":   {Type: sh.FileDir, Executable: true},
			"/home/x": {Type: sh.FileDir, Executable: true},
			"/tmp":    {Type: sh.FileDir, Executable: true},
			"/file":   {Type: sh.FileRegular},
		},
	}

	// Setup buffers for I/O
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
		Commands: []sh.Command{DummyCommand{}},
	}

	tests := []struct {
		cmd     string
		wantPWD string
		wantErr string
	}{
		{"cd /home", "/home", ""},
		{"cd /tmp", "/tmp", ""},
		{"cd /file", "", "cd: can't cd: \"/file\" is not a directory"},
		{"cd /doesnotexist", "", "cd: couldn't stat: file not found: /doesnotexist"},
	}

	for _, tt := range tests {
		before_PWD := runner.Env["PWD"]
		stdout.Reset()
		stderr.Reset()

		input := strings.NewReader(tt.cmd)
		err := runner.RunText(ctx, input)

		if tt.wantErr != "" {
			if err == nil || !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("cmd %q: expected error %q, got %q", tt.cmd, tt.wantErr, stderr.String())
			}
		} else if err != nil {
			t.Errorf("cmd %q: unexpected error: %v", tt.cmd, err)
		}

		got := runner.Env["PWD"]
		if tt.wantPWD == "" && got != before_PWD {
			t.Errorf("cmd %q: expected PWD %q, got %q", tt.cmd, before_PWD, got)
		}
		if tt.wantPWD != "" && got != tt.wantPWD {
			t.Errorf("cmd %q: expected PWD %q, got %q", tt.cmd, tt.wantPWD, got)
		}
	}
}

func TestRunnerCDAndEcho(t *testing.T) {
	ctx := context.Background()

	// In-memory FS
	fs := &MemFS{
		Files: map[string]sh.FileInfo{
			"/":       {Type: sh.FileDir, Executable: true},
			"/home":   {Type: sh.FileDir, Executable: true},
			"/home/x": {Type: sh.FileDir, Executable: true},
			"/tmp":    {Type: sh.FileDir, Executable: true},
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
		Commands: []sh.Command{DummyCommand{}},
	}

	tests := []struct {
		cmds    string
		wantPWD string
		wantOut string
		wantErr string
	}{
		{
			"cd /home\necho $PWD",
			"/home",
			"/home\n",
			"",
		},
		{
			"cd /tmp\necho $PWD",
			"/tmp",
			"/tmp\n",
			"",
		},
		{
			"cd /doesnotexist\necho $PWD",
			"/", // PWD unchanged
			"/\n",
			"cd: couldn't stat: file not found: /doesnotexist",
		},
	}

	for _, tt := range tests {
		stdout.Reset()
		stderr.Reset()
		runner.Env["PWD"] = "/" // reset PWD before each test

		input := strings.NewReader(tt.cmds)
		err := runner.RunText(ctx, input)

		if tt.wantErr != "" {
			t.Logf("stderr bytes: %q", stderr.String())
			if !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("cmds %q: expected error %q, got %q", tt.cmds, tt.wantErr, stderr.String())
			}
		} else if err != nil {
			t.Errorf("cmds %q: unexpected error: %v", tt.cmds, err)
		}

		if got := runner.Env["PWD"]; got != tt.wantPWD {
			t.Errorf("cmds %q: expected PWD %q, got %q", tt.cmds, tt.wantPWD, got)
		}

		if out := stdout.String(); out != tt.wantOut {
			t.Errorf("cmds %q: expected stdout %q, got %q", tt.cmds, tt.wantOut, out)
		}
	}
}

func TestRunnerExitCodeTracking(t *testing.T) {
	ctx := context.Background()

	// Minimal in-memory FS
	fs := &MemFS{
		Files: map[string]sh.FileInfo{
			"/":     {Type: sh.FileDir, Executable: true},
			"/home": {Type: sh.FileDir, Executable: true},
		},
	}

	var stdout, stderr bytes.Buffer

	runner := &sh.Runner{
		Env: map[string]string{
			"PWD":  "/",
			"HOME": "/home",
		},
		FS:          fs,
		Stdin:       strings.NewReader(""),
		Stdout:      &stdout,
		Stderr:      &stderr,
		Commands:    []sh.Command{DummyCommand{}},
		StopOnError: false, // continue even after failures
	}

	script := `
echo first
cd /doesnotexist
echo second
cd /home
echo third
`

	err := runner.RunText(ctx, strings.NewReader(script))
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	// Split stdout lines
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	wantLines := []string{"first", "second", "third"}
	if len(lines) != len(wantLines) {
		t.Fatalf("Expected %d lines, got %d: %v", len(wantLines), len(lines), lines)
	}
	for i, want := range wantLines {
		if lines[i] != want {
			t.Errorf("Line %d: expected %q, got %q", i+1, want, lines[i])
		}
	}

	// Check $? after each command (simplified by manually inspecting last value)
	lastExit, _ := strconv.Atoi(runner.Env["?"])
	if lastExit != 0 {
		t.Errorf("Expected final $? to be 0 (last cd /home succeeded), got %d", lastExit)
	}

	// stderr should contain the cd error
	if !strings.Contains(stderr.String(), "cd: couldn't stat") {
		t.Errorf("Expected stderr to contain cd error, got %q", stderr.String())
	}
}
