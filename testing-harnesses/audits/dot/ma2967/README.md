# MA2967 · Move the audit to the integrated DF92/93 owner

Read-only integrated close: `619728c8156c3cf814211c0eee9e356c83e35194`.
Engine blob `bcdd973656f44d850732d9949b40186f7c7b0b07`.
The [integration receipt](https://github.com/insightlabs38-pixel/zeros3/blob/619728c8156c3cf814211c0eee9e356c83e35194/testing-harnesses/deep-frontier/DF92/README.md)
reports the fast and authority suites plus targeted race. These
are upstream's results, not tests rerun by this step.

The GitHub connector supplied the root-file diff and the exact
tree identities. Reconstruct only four modified/new root files
over the pinned DF91 overlay and require exact blob matches.
No owner branch is checked out for writes. Use
`bash ma2967/upstream-overlay.sh` in the recovered worktree.

DF92 caches only discovery, not present-file proof. Do not remove
or defer the promised every-pass live-file length verification to
save lstat work. DF93 keeps the successful authority roster for
stats; a port must retain it. Fresh directions after the port:
exact same-capture metadata reuse in stats and proportional
inventory maintenance, each against the full scan oracles.
