# MA1645: qualify prefix worker retirement on durable multipart abort

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](df78-retire-prefix-on-abort.patch).

Notify the background prefix worker only after the normal abort
journal append succeeds. It exits before another chunk read;
a read already underway is not cancelled. Failed aborts do not
signal it. The retained objects, references, abort outcome,
verification and file formats are unchanged.

[MA1642](../MA1642/RESULT.md) isolated the work avoided: a valid
16 MiB part that required 240 prefix reads took one after the
abort in a controlled test. The clean fixture separately checks
a signed abort, signed sibling completion and exact reopened
sibling bytes. Existing prefix lifecycle and concurrency checks
also exercise replacement, subset selection and close.

Passed four focused and three race suites, exact zero-fuzz
application, the unchanged producer table and Linux builds
for amd64 and arm64. Not stacked with the existing MA1641 bundle.
