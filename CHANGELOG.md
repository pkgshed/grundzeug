# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

<!-- wlz:releases -->

<!-- BEGIN wlz:release 0.3.0 -->
## [0.3.0] (2026-12-06)

### Added

* `cliapp.Main` runs a program as the process: it passes a context and the arguments to the program, and exits with the status that the program returns. An interrupt or a termination signal cancels the context, and a second one ends the process at once.

### Fixed

* A question that a signal ends returns `ErrCancelled`. Before, bubbletea caught a termination signal as well, and the question ended with its preselected answer, or hung.

<!-- wlz:data date=2026-12-06 hash=h1:sFkci/Tp1NeswkIFNGxLnQ
Added:
  - body: "* `cliapp.Main` runs a program as the process: it passes a context and the arguments to the program, and exits with the status that the program returns. An interrupt or a termination signal cancels the context, and a second one ends the process at once."
Fixed:
  - body: "* A question that a signal ends returns `ErrCancelled`. Before, bubbletea caught a termination signal as well, and the question ended with its preselected answer, or hung."
-->
<!-- END wlz:release 0.3.0 -->

<!-- BEGIN wlz:release 0.2.0 -->
## [0.2.0] (2026-12-06)

### Added

* The `kongrun` package runs the command line of a program with kong: it runs the selected command, names it as the component of messages, and reports a command line that kong rejects as a usage error. Its `Help` and `Completion` commands give a program the help of a command and the completion of bash, zsh, fish, PowerShell, and Nushell.

### Changed

* **Breaking:** The `cli` package is now `cliapp`, so it no longer collides with the names of programs, such as a grammar type called `cli`. Import `github.com/pkgshed/grundzeug/cliapp` instead.

<!-- wlz:data date=2026-12-06 hash=h1:HJOnKFfjwNen/oPxUT/f7g
Added:
  - body: "* The `kongrun` package runs the command line of a program with kong: it runs the selected command, names it as the component of messages, and reports a command line that kong rejects as a usage error. Its `Help` and `Completion` commands give a program the help of a command and the completion of bash, zsh, fish, PowerShell, and Nushell."
Changed:
  - breaking: true
    body: "* The `cli` package is now `cliapp`, so it no longer collides with the names of programs, such as a grammar type called `cli`. Import `github.com/pkgshed/grundzeug/cliapp` instead."
-->
<!-- END wlz:release 0.2.0 -->

<!-- BEGIN wlz:release 0.1.0 -->
## [0.1.0] (2026-12-06)

### Added

* The `terminal` package tells whether a stream is a terminal, and paints text for it with a painter that follows `NO_COLOR` and a dumb terminal.
* The `prompts` package asks questions on the terminal: one line or several lines of text, one or several choices, and yes or no. The questions take a context and draw on stderr, and a cancelled question returns `ErrCancelled`.
* The `cli` package holds the runtime of a program with its streams, clock, and environment, the palette, the layout of errors and notes on stderr, JSON output, usage errors, and the version of a build.

<!-- wlz:data date=2026-12-06 hash=h1:NIhIdP7O+bdr/uOd5UKZ6g
Added:
  - body: "* The `terminal` package tells whether a stream is a terminal, and paints text for it with a painter that follows `NO_COLOR` and a dumb terminal."
  - body: "* The `prompts` package asks questions on the terminal: one line or several lines of text, one or several choices, and yes or no. The questions take a context and draw on stderr, and a cancelled question returns `ErrCancelled`."
  - body: "* The `cli` package holds the runtime of a program with its streams, clock, and environment, the palette, the layout of errors and notes on stderr, JSON output, usage errors, and the version of a build."
-->
<!-- END wlz:release 0.1.0 -->

<!-- BEGIN wlz:links -->
[0.3.0]: https://github.com/pkgshed/grundzeug/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/pkgshed/grundzeug/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/pkgshed/grundzeug/releases/tag/v0.1.0
<!-- END wlz:links -->
