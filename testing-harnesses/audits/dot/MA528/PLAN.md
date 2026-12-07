# MA528: does the V1 scanner change improve actual Store.Verify?

Use exact MA511 original vs MA523 candidate. Construct once and pin fixtures with 4,096 real keys in three normal local stores: compact active log, JSON active log, and a compact log with history sealed via the ordinary engine maintenance path. Reopen the same trees with the read-only shared store code. Measure existing Store.Verify(false), not repeated synthetic raw frames, confirm valid journal sequence/manifests, and hash the complete result. Confirm inventory remains unchanged after every comparison.

Repeat six mirrored saved-binary processes including aliases. Report exact process CPU and bytes without treating scans within a process as independent. Require ≥5% useful CPU in two actual settings above alias and no repeated control regression before any scope selection. If whole verification is neutral, keep MA523 as a tested scanner-specific optimization only, not a default or a claim about recovery/store opening.
