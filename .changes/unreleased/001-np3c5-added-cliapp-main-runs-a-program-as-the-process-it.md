---
kind: Added
---
* `cliapp.Main` runs a program as the process: it passes a context and the arguments to the program, and exits with the status that the program returns. An interrupt or a termination signal cancels the context, and a second one ends the process at once.
