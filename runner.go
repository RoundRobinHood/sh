package sh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"mvdan.cc/sh/v3/expand"
	"mvdan.cc/sh/v3/syntax"
)

type Runner struct {
	// Env should not be accessed while the runner is running
	Env            map[string]string
	Commands       []Command
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	FS             any

	StopOnError bool

	currentCtx context.Context
	cfg        *expand.Config
	cmdMap     map[string]Command
}

func (r *Runner) init() error {
	if r.Env == nil {
		r.Env = map[string]string{}
	}
	if r.cfg == nil {
		r.cfg = &expand.Config{
			Env: EnvImplementation{
				ExportedEnv: r.Env,
			},
			CmdSubst: func(w io.Writer, cs *syntax.CmdSubst) error {
				syntax.DebugPrint(os.Stdout, cs)
				subsh := r.Clone()
				subsh.Stdout = w

				ctx := context.Background()
				if r.currentCtx != nil {
					ctx = r.currentCtx
				}

				err := subsh.RunNode(ctx, &syntax.File{
					Name:  "",
					Stmts: cs.Stmts,
					Last:  cs.Last,
				})
				var s ExitStatus
				if err != nil && !errors.As(err, &s) {
					return err
				} else {
					return nil
				}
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

	if _, ok := r.Env["?"]; !ok {
		r.Env["?"] = "0"
	}

	return nil
}

func (r *Runner) Clone() *Runner {
	newEnv := map[string]string{}
	maps.Copy(newEnv, r.Env)
	newCommands := slices.Clone(r.Commands)

	return &Runner{
		Env:         newEnv,
		Commands:    newCommands,
		Stdin:       r.Stdin,
		Stdout:      r.Stdout,
		Stderr:      r.Stderr,
		FS:          r.FS,
		StopOnError: r.StopOnError,
	}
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

func (r *Runner) RunNode(ctx context.Context, node syntax.Node) (err error) {
	syntax.DebugPrint(os.Stdout, node)
	defer func() {
		var exit ExitStatus
		if err == nil {
			r.Env["?"] = "0"
		} else if errors.As(err, &exit) {
			r.Env["?"] = fmt.Sprint(int(exit))
		}
	}()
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

			if args[0] == "cd" {
				if len(args) == 1 {
					return nil
				}
				if len(args) > 2 {
					fmt.Fprint(r.Stderr, "cd: too many arguments")
					return ExitStatus(1)
				}
				path := ""
				if args[1][0] != '/' {
					path = filepath.Clean(filepath.Join(r.Env["PWD"], args[1]))
				} else {
					path = filepath.Clean(args[1])
				}
				if handler, ok := r.FS.(StatHandler); ok {
					if info, err := handler.Stat(ctx, path); err != nil {
						fmt.Fprintf(r.Stderr, "cd: couldn't stat: %v", err)
						return ExitStatus(1)
					} else {
						if info.Type != FileDir {
							fmt.Fprintf(r.Stderr, "cd: can't cd: %q is not a directory", path)
							return ExitStatus(1)
						}
						if !info.Executable {
							fmt.Fprintf(r.Stderr, "cd: invalid permissions to cd into %q", path)
							return ExitStatus(1)
						}
					}
				}

				r.Env["PWD"] = path
				return nil
			} else if cmd, ok := r.cmdMap[args[0]]; !ok {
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
	case *syntax.BinaryCmd:
		switch base.Op {
		case syntax.AndStmt:
			xErr := r.RunNode(ctx, base.X)
			if xErr != nil {
				return xErr
			}

			return r.RunNode(ctx, base.Y)
		case syntax.OrStmt:
			xErr := r.RunNode(ctx, base.X)
			if xErr == nil {
				return nil
			}

			return r.RunNode(ctx, base.Y)
		case syntax.Pipe:
			x_runner := r.Clone()
			y_runner := r.Clone()

			y_stdin, x_stdout := io.Pipe()
			x_runner.Stdout = x_stdout
			y_runner.Stdin = y_stdin

			go func() {
				x_runner.RunNode(ctx, base.X)
				x_stdout.Close()
			}()

			err := y_runner.RunNode(ctx, base.Y)
			y_stdin.Close()

			return err
		default:
			return fmt.Errorf("Unrecognized binary Op: %v", base.Op)
		}
	case *syntax.Stmt:
		return r.RunNode(ctx, base.Cmd)
	case *syntax.File:
		for _, stmt := range base.Stmts {
			if err := r.RunNode(ctx, stmt); err != nil {
				var exit ExitStatus
				if errors.As(err, &exit) && !r.StopOnError {
					r.Env["?"] = fmt.Sprint(int(exit))
				} else {
					return err
				}
			}
		}
		exit, _ := strconv.Atoi(r.Env["?"])
		if exit != 0 {
			return ExitStatus(exit)
		} else {
			return nil
		}
	default:
		return fmt.Errorf("Unrecognized node type: %T", node)
	}
}
