# MA3194 · Prove exact reread despite unchanged file attributes

Additional qualification of the MA3192 candidate (engine
`001a2e3a71c33aaff5bbaecae794394cd9084089`). Two valid snapshot
IDs with identical page-digest lists received separate index arrays.
Replaced a descriptor with another valid frame after a controlled
local recovery while preserving inode, length, and mtime. A new
signed session rejected reuse of the old index and returned the
new checked manifest, byte-identical to a fresh non-session read.
The result changed from the old signed reply as intended.

The normal and race lanes both passed. No new engine change.
This deliberately probes a new session's fresh verification, not
how existing tokens behave under unsupported out-of-band live edits.
