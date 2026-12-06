---
kind: Fixed
---
* A question that a signal ends returns `ErrCancelled`. Before, bubbletea caught a termination signal as well, and the question ended with its preselected answer, or hung.
