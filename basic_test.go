package sh_test

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/RoundRobinHood/sh"
)

// ---- mock commands ----

// Echo just writes its arguments (excluding argv[0]) to Stdout with spaces.
type Echo struct{}

func (Echo) Identifier() string { return "echo" }
func (Echo) Run(ctx sh.CommandContext) int {
	for i, arg := range ctx.Args[1:] {
		if i > 0 {
			io.WriteString(ctx.Stdout, " ")
		}
		io.WriteString(ctx.Stdout, arg)
	}
	io.WriteString(ctx.Stdout, "\n")
	return 0
}

// Cat just copies stdin to stdout.
type Cat struct{}

func (Cat) Identifier() string { return "cat" }
func (Cat) Run(ctx sh.CommandContext) int {
	_, err := io.Copy(ctx.Stdout, ctx.Stdin)
	if err != nil {
		return 1
	}
	return 0
}

// ---- helpers ----

func newRunner(stdin io.Reader, stdout, stderr io.Writer, env map[string]string) *sh.Runner {
	if stdin == nil {
		rIn, wIn := io.Pipe()
		wIn.Close()
		stdin = rIn
	}
	if env == nil {
		env = map[string]string{}
	}
	return &sh.Runner{
		Env:      env,
		Commands: []sh.Command{Echo{}, Cat{}},
		Stdin:    stdin,
		Stdout:   stdout,
		Stderr:   stderr,
	}
}

// ---- tests ----

func TestEcho(t *testing.T) {
	var out, errbuf bytes.Buffer
	r := newRunner(nil, &out, &errbuf, nil)

	ctx := context.Background()
	if runErr := r.RunText(ctx, strings.NewReader("echo hello world")); runErr != nil {
		t.Fatalf("RunText failed: %v", runErr)
	}

	got := out.String()
	want := "hello world\n"
	if got != want {
		t.Errorf("unexpected output from echo: got %q, want %q", got, want)
	}
	if errbuf.Len() > 0 {
		t.Errorf("unexpected stderr: %s", errbuf.String())
	}
}

func TestCat(t *testing.T) {
	var out, errbuf bytes.Buffer
	in := strings.NewReader("this is stdin")
	r := newRunner(in, &out, &errbuf, nil)

	ctx := context.Background()
	if runErr := r.RunText(ctx, strings.NewReader("cat")); runErr != nil {
		t.Fatalf("RunText failed: %v", runErr)
	}

	got := out.String()
	want := "this is stdin"
	if got != want {
		t.Errorf("unexpected output from cat: got %q, want %q", got, want)
	}
	if errbuf.Len() > 0 {
		t.Errorf("unexpected stderr: %s", errbuf.String())
	}
}

func TestEnvExpansion(t *testing.T) {
	var out, errbuf bytes.Buffer
	env := map[string]string{
		"HOME": "/home/kitten",
		"FOO":  "bar",
	}
	r := newRunner(nil, &out, &errbuf, env)

	ctx := context.Background()
	// try multiple env vars in one echo
	if runErr := r.RunText(ctx, strings.NewReader("echo ~/hi.txt $HOME $FOO ${HI:-no}")); runErr != nil {
		t.Fatalf("RunText failed: %v", runErr)
	}

	got := out.String()
	want := "/home/kitten/hi.txt /home/kitten bar no\n"
	if got != want {
		t.Errorf("unexpected output from echo with env: got %q, want %q", got, want)
	}
	if errbuf.Len() > 0 {
		t.Errorf("unexpected stderr: %s", errbuf.String())
	}
}
