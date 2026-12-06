# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

<!-- wlz:releases -->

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
[0.1.0]: https://github.com/pkgshed/grundzeug/releases/tag/v0.1.0
<!-- END wlz:links -->
