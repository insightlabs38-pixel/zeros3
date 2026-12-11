# MA1646: qualify private transaction reopen workspace

Pinned DF77/78 `6f3505b4ce112793e6ea6245bd2485b0f8933416`,
engine blob `4eda202b6796f965c3d532772ecff10648ae3a61`.
[Standalone patch](df7778-confirmed-unit-workspace.patch).

Owner redo reuses one byte-comparison buffer. Reading a segment
reuses one standard-library HMAC verifier keyed for that same
store. Reset starts the same independently authenticated record.
The existing constant-time comparison, whole frame bytes, key,
store binding, sequencing and refusal paths are unchanged.
Shared opens already had a comparison buffer and retain it.

[MA1644](../MA1644/RESULT.md) measured 4,096-unit native reopen:
owner allocation count 33,881 to 9,314 and shared 29,710 to 9,238.
These are fixture results. [MA1643](../MA1643/RESULT.md) explains
why transaction read/scan, not page counting, is the stronger
allocation target on the tested checkpoint.

Four focused and three race tests passed, including 1,024 actual
units for owner and shared opens, all exact bytes and signed
survivor reads, one-barrier publication and writer selection.
Linux amd64/arm64 builds, zero-fuzz reconstruction and producer
identity passed with an unchanged checksum table.
