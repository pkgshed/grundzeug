// Package cliapp holds what the command line programs of pkgshed share: the
// runtime with the streams and the environment of the process, the palette
// that paints their output, the layout of their messages on stderr, JSON
// output, usage errors, and the version of a build.
//
// The package imports no command line parser, so every package of a
// program can use it, for example to return a usage error.
package cliapp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/pkgshed/grundzeug/terminal"
)

// Runtime holds what commands take from the process: the streams, whether
// they are terminals, the clock, and the environment. Tests replace it. A
// program embeds it in a runtime of its own to add what only it needs.
type Runtime struct {
	// Program is the name of the command, such as "wlz". Each message on
	// stderr starts with it, and the help below a usage error names it.
	Program string
	// PaintedPrograms names further programs whose quoted commands the
	// messages paint like those of Program, such as "git".
	PaintedPrograms []string

	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
	// Painter paints the text for Stdout, and StderrPainter the text for
	// Stderr. Each leaves the text plain when its stream is no terminal.
	Painter       terminal.Painter
	StderrPainter terminal.Painter
	// StdoutIsTerminal reports whether Stdout is a terminal, which gets
	// indented JSON even when NO_COLOR keeps the colours off.
	StdoutIsTerminal bool

	// Getenv returns the value of an environment variable.
	Getenv func(string) string
	// Now returns the current time. Tests set a fixed clock.
	Now func() time.Time

	// Directory is the directory that an option such as -C names, or
	// empty for the current one.
	Directory string
	// Command is the command that runs, once the parser knows it. It is
	// the component of the messages on stderr, unless an error names
	// another.
	Command string
}

// NewRuntime builds the runtime of the process for a program, with the
// streams, the clock, and the environment of the process.
func NewRuntime(program string) *Runtime {
	return &Runtime{
		Program:          program,
		Stdout:           os.Stdout,
		Stderr:           os.Stderr,
		Stdin:            os.Stdin,
		Painter:          terminal.PainterFor(os.Stdout, os.Getenv),
		StderrPainter:    terminal.PainterFor(os.Stderr, os.Getenv),
		StdoutIsTerminal: terminal.IsTerminal(os.Stdout),
		Getenv:           os.Getenv,
		Now:              time.Now,
	}
}

// Println prints a line on stdout.
func (rt *Runtime) Println(line string) {
	_, _ = fmt.Fprintln(rt.Stdout, line)
}

// PrintLines prints each line on stdout.
func (rt *Runtime) PrintLines(lines []string) {
	for _, line := range lines {
		rt.Println(line)
	}
}

// WorkingDirectory is the directory that Directory names, or the current
// one.
func (rt *Runtime) WorkingDirectory() string {
	if rt.Directory == "" {
		return "."
	}

	return rt.Directory
}

// AbsoluteDirectory is the working directory as an absolute path.
func (rt *Runtime) AbsoluteDirectory() (string, error) {
	directory := rt.WorkingDirectory()

	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", fmt.Errorf("resolve directory %q: %w", directory, err)
	}

	return absolute, nil
}

// Resolve resolves a path from the command line against the working
// directory, as if the program started there.
func (rt *Runtime) Resolve(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}

	base, err := rt.AbsoluteDirectory()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, path), nil
}

// programs lists the programs whose quoted commands the messages paint.
func (rt *Runtime) programs() []string {
	return append([]string{rt.Program}, rt.PaintedPrograms...)
}

// Palette paints output for stdout.
func (rt *Runtime) Palette() Palette {
	return NewPalette(rt.Painter, rt.programs()...)
}

// ErrorPalette paints errors and notes for stderr.
func (rt *Runtime) ErrorPalette() Palette {
	return NewPalette(rt.StderrPainter, rt.programs()...)
}
