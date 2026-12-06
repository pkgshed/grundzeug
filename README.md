# grundzeug

grundzeug is a Go module with what the command line programs of pkgshed share, such as [wandelzeug](https://github.com/pkgshed/wandelzeug) and [freigabezeug](https://github.com/pkgshed/freigabezeug). It keeps their output alike: the same colours, the same layout of errors and notes, the same JSON, and the same questions on the terminal.

This page is for people who work on one of those programs, or who write a new one in their style.

## Packages

The module has three packages:

| Package | What it holds |
|---|---|
| `terminal` | Whether a stream is a terminal, and a painter for text, which follows `NO_COLOR` and a dumb terminal |
| `prompts` | Questions on the terminal with [huh](https://github.com/charmbracelet/huh), which take a context and draw on stderr |
| `cli` | The runtime of a program, the palette, the layout of messages on stderr, JSON output, usage errors, and the version of a build |

`cli` imports no command line parser, so every package of a program can use it.

## Install

To add the module to a program, run the following command in the module of the program:

```sh
go get github.com/pkgshed/grundzeug
```

The module needs Go 1.26 or later.

## Use the runtime

`cli.Runtime` holds what commands take from the process: the streams, whether they are terminals, the clock, and the environment. A program builds it once and embeds it in a runtime of its own, which adds what only that program needs:

```go
type runtime struct {
	*cli.Runtime
	asker asker
}

func defaultRuntime() *runtime {
	return &runtime{Runtime: cli.NewRuntime("wlz"), asker: prompts.Terminal{}}
}
```

Tests build a `cli.Runtime` with buffers as streams and a fixed clock.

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
os.Exit(rt.Report(err, cli.Explainer{ExitStatus: exitStatus}))
```

An error says more about itself through methods, which `Report` finds anywhere in the chain of the error:

- `Help() string` returns how to fix the error, which follows on a `help:` line.
- `Component() string` names the part of the program that reports the error, when that part is not the command that runs, such as `tag helper`.

`cli.Usagef` returns a usage error. Its help points to the usage of the program, and its exit status is 2.

The `cli.Explainer` holds what only the program knows about its errors: its exit statuses, the problems to list below an error, and a cap on them.

To print a note, such as why a command has nothing to do, call `rt.Note`.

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
