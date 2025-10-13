package sh_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/RoundRobinHood/sh"
)

func TestCmdSubst(t *testing.T) {
	ctx := context.Background()

	var stdout, stderr bytes.Buffer

	runner := &sh.Runner{
		Env: map[string]string{
			"HOME": "/home/x",
		},
		Stdin:    strings.NewReader(""),
		Stdout:   &stdout,
		Stderr:   &stderr,
		Commands: []sh.Command{Echo{}, Cat{}},
	}

	tests := []struct {
		cmd     string
		wantOut string
	}{
		{
			"echo hi | echo \"stdin: $(cat)\"",
			"stdin: hi\n",
		},
		{
			"echo $(echo hi)",
			"hi\n",
		},
	}

	for _, tt := range tests {
		stdout.Reset()
		stderr.Reset()

		input := strings.NewReader(tt.cmd)
		err := runner.RunText(ctx, input)
		if err != nil {
			t.Errorf("cmd %q: unexpected error: %v", tt.cmd, err)
			continue
		}

		if tt.wantOut != stdout.String() {
			t.Errorf("cmd %q: wrong output: want %q, got %q", tt.cmd, tt.wantOut, stdout.String())
		}
	}
}
