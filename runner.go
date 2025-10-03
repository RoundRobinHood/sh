package sh

import (
	"context"
	"fmt"
	"io"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

type Runner struct {
	// Env should not be accessed while the runner is running
	Env            map[string]string
	Commands       []Command
	Stdin          io.Reader
	Stdout, Stderr io.Writer

	cfg    *expand.Config
	cmdMap map[string]Command
}

func (r *Runner) init() error {
	if r.cfg == nil {
		r.cfg = &expand.Config{
			Env: EnvImplementation{
				ExportedEnv: r.Env,
			},
		}
	}

	if r.Stdin == nil || r.Stdout == nil || r.Stderr == nil {
		return fmt.Errorf("can't init: missing stream(s) for runner")
	}

	cmdMap := map[string]Command{}
	for _, cmd := range r.Commands {
		cmdMap[cmd.Identifier()] = cmd
	}
	r.cmdMap = cmdMap

	return nil
}

// RunText takes in a string with the current runner information and executes it.
// It is designed for explicit command+response (background tasks are waited on before return, when implemented)
func (r *Runner) RunText(ctx context.Context, input io.Reader) error {
	file, err := syntax.NewParser().Parse(input, "")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFailedParsing, err)
	}

	if err := r.init(); err != nil {
		return err
	}

	return r.RunNode(ctx, file)
}

func (r *Runner) RunNode(ctx context.Context, node syntax.Node) error {
	if err := r.init(); err != nil {
		return err
	}

	switch base := node.(type) {
	case *syntax.CallExpr:
		if len(base.Args) > 0 {
			args, err := expand.Fields(r.cfg, base.Args...)
			if err != nil {
				return err
			}

			if cmd, ok := r.cmdMap[args[0]]; !ok {
				fmt.Fprintf(r.Stderr, "%s: command does not exist", args[0])
				return ExitStatus(1)
			} else {
				result := cmd.Run(CommandContext{
					Args:   args,
					Stdin:  r.Stdin,
					Stdout: r.Stdout,
					Stderr: r.Stderr,
					Env:    r.Env,
					Ctx:    ctx,
				})
				if result != 0 {
					return ExitStatus(result)
				} else {
					return nil
				}
			}
		}
		return nil
	case *syntax.Stmt:
		return r.RunNode(ctx, base.Cmd)
	case *syntax.File:
		for _, stmt := range base.Stmts {
			if err := r.RunNode(ctx, stmt); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("Unrecognized node type: %T", node)
	}
}
