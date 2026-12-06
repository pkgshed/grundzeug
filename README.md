# grundzeug

grundzeug is a Go module with what the command line programs of pkgshed share, such as [wandelzeug](https://github.com/pkgshed/wandelzeug) and [freigabezeug](https://github.com/pkgshed/freigabezeug). It keeps their output alike: the same colours, the same layout of errors and notes, the same JSON, and the same questions on the terminal.

This page is for people who work on one of those programs, or who write a new one in their style.

## Packages

The module has four packages:

| Package | What it holds |
|---|---|
| `terminal` | Whether a stream is a terminal, and a painter for text, which follows `NO_COLOR` and a dumb terminal |
| `prompts` | Questions on the terminal with [huh](https://github.com/charmbracelet/huh), which take a context and draw on stderr |
| `cliapp` | The runtime of a program, the palette, the layout of messages on stderr, JSON output, usage errors, and the version of a build |
| `kongrun` | The runner of a command line with [kong](https://github.com/alecthomas/kong), and the commands for help and shell completion |

`cliapp` imports no command line parser, so every package of a program can use it. Only `kongrun` imports kong.

## Install

To add the module to a program, run the following command in the module of the program:

```sh
go get github.com/pkgshed/grundzeug
```

The module needs Go 1.26 or later.

## Use the runtime

`cliapp.Runtime` holds what commands take from the process: the streams, whether they are terminals, the clock, and the environment. A program builds it once and embeds it in a runtime of its own, which adds what only that program needs:

```go
type runtime struct {
	*cliapp.Runtime
	asker asker
}

func defaultRuntime() *runtime {
	return &runtime{Runtime: cliapp.NewRuntime("wlz"), asker: prompts.Terminal{}}
}
```

Tests build a `cliapp.Runtime` with buffers as streams and a fixed clock.

## Report errors and notes

Each message on stderr starts with the name of the program, a label, and the component that reports it, which is the command that runs. Further lines belong to the message and are indented:

```
wlz: error: batch: the change data changed since the plan
  help: plan again with "wlz next --json"
wlz: note: next: nothing to release, no unreleased changes in .changes/unreleased
```

To report the error of a command, pass it to `Report`, and exit with the status that it returns:

```go
rt.Command = "batch"
os.Exit(rt.Report(err, cliapp.Explainer{ExitStatus: exitStatus}))
```

An error says more about itself through methods, which `Report` finds anywhere in the chain of the error:

- `Help() string` returns how to fix the error, which follows on a `help:` line.
- `Component() string` names the part of the program that reports the error, when that part is not the command that runs, such as `tag helper`.

`cliapp.Usagef` returns a usage error. Its help points to the usage of the program, and its exit status is 2.

The `cliapp.Explainer` holds what only the program knows about its errors: its exit statuses, the problems to list below an error, and a cap on them.

To print a note, such as why a command has nothing to do, call `rt.Note`.

## Run as the process

`cliapp.Main` runs a program as the process. It passes a context and the arguments after the name of the program to a function, and ends the process with the exit status that the function returns:

```go
func main() {
	cliapp.Main(func(ctx context.Context, args []string) int {
		return run(ctx, args, defaultRuntime())
	})
}
```

An interrupt, such as Ctrl+C, or a termination signal cancels the context, so the program can stop on its own terms, for example by ending a question or a command that it runs. A second signal ends the process at once.

## Run the command line

`kongrun.Run` parses the arguments into the grammar of the program, runs the command that they select, reports its error, and returns the exit status. It names the selected command as the component of the messages, and reports a command line that kong rejects as a usage error:

```go
type commandLine struct {
	Directory string           `short:"C" name:"directory" complete:"dirs" help:"Run as if started in DIR."`
	Version   kong.VersionFlag `name:"version" help:"Print the version and quit."`

	Next       nextCmd            `cmd:"" help:"Print the version that a bump yields."`
	Help       kongrun.Help       `cmd:"" help:"Show the help of a command."`
	Completion kongrun.Completion `cmd:"" help:"Print a shell completion script."`
}

func run(ctx context.Context, args []string, rt *runtime) int {
	return kongrun.Run(ctx, rt.Runtime, args, kongrun.Program[commandLine]{
		Description: "Records changes and adds them to the changelog as releases.",
		Version:     cliapp.Version(version),
		Bindings:    []any{rt},
		Parsed:      func(grammar *commandLine) { rt.Directory = grammar.Directory },
		Explainer:   explainer,
	})
}
```

The `Run` method of a command gets the bindings by their type, the context as a `context.Context`, and the parser as a `*kong.Kong`.

`kongrun.Help` shows the help of a command, as `PROGRAM COMMAND --help` does. `kongrun.Completion` prints a completion script for bash, zsh, fish, PowerShell, or Nushell, and answers the script with the commands, the options, and the values that come next. The values come from an `enum` tag, or from a `complete` tag such as `complete:"major,minor,patch"`, and `complete:"dirs"` completes directories. A command that implements `kongrun.FlagExcluder` leaves out the options that don't go with those that a command line holds already.

## Print JSON

`rt.PrintJSON` prints one JSON value on stdout. Without a terminal, the value is compact and plain, which is the form for programs. On a terminal, it is indented, and coloured unless `NO_COLOR` is set.

## Development

[just](https://just.systems) runs the same recipes locally and in CI. To run every check, run the following command:

```sh
just ci
```

`just ci` lints the code with the pinned golangci-lint, verifies the module, runs the tests with the race detector, and checks the change files with the `wlz` on your `PATH`. To format the code, run `just fmt`.

## Record changes

grundzeug keeps its changelog with [wandelzeug](https://github.com/pkgshed/wandelzeug). To record a change that the users of the module notice, run `wlz new`, and commit the change file together with the change. For work without anything notable, run `wlz new --empty`.

Never edit `CHANGELOG.md` by hand, because a release writes it from the change files.

## Release

[freigabezeug](https://github.com/pkgshed/freigabezeug) releases grundzeug: it asks wandelzeug for the next version, has it write the release into the changelog, commits, and creates an annotated tag. To release, run the following commands on a clean checkout of `main`:

```sh
frz release
git push --follow-tags
```

To see the next release without changing anything, run `frz plan`, or `frz release --dry-run` for the checks that come before the write.
