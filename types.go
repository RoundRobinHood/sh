package sh

import (
	"context"
	"errors"
	"fmt"
	"io"

	"mvdan.cc/sh/v3/expand"
)

type CommandContext struct {
	Args           []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Env            map[string]string
	Ctx            context.Context
}

type Command interface {
	Identifier() string
	Run(ctx CommandContext) int
}

// Temp EnvImplementation for basic export & expand stuff
type EnvImplementation struct {
	ExportedEnv map[string]string
}

func (e EnvImplementation) Get(key string) expand.Variable {
	if value, ok := e.ExportedEnv[key]; ok {
		return expand.Variable{
			Set:      true,
			Local:    false,
			Exported: true,
			ReadOnly: false,
			Kind:     expand.String,
			Str:      value,
		}
	} else {
		return expand.Variable{}
	}
}

func (e EnvImplementation) Each(f func(name string, vr expand.Variable) bool) {
	for key, value := range e.ExportedEnv {
		if !f(key, expand.Variable{
			Set:      true,
			Local:    false,
			Exported: true,
			ReadOnly: false,
			Kind:     expand.String,
			Str:      value,
		}) {
			return
		}
	}
}

var ErrFailedParsing = errors.New("failed to parse")

type ExitStatus int

func (e ExitStatus) Error() string {
	return fmt.Sprintf("Command exited with ExitStatus: %d", int(e))
}

type FileType int

const (
	FileNone FileType = iota
	FileRegular
	FileDir
	FileSymlink
)

type FileInfo struct {
	Type       FileType
	Executable bool
	Readable   bool
	Writable   bool
	Target     string
}

type StatHandler interface {
	Stat(ctx context.Context, path string) (FileInfo, error)
}
