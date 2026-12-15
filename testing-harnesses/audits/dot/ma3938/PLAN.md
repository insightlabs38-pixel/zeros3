# MA3938: metadata verifier frame reads and scratch reuse
Compare the original two positional reads per frame, 32 KiB bounded
sequential buffering of the first scan, reuse of the existing checked
frame scratch for tree reads, and both together. The same disk file
is verified on every arm: binding, both SHA-256 passes, tree shape,
full checkpoint comparison, and frame coverage remain unchanged.
Warm elapsed is not physical-device latency; measure actual first
scan ReadAt calls and bytes separately. Real small and wide stores,
ordinary/race, and stock checkpoint and snapshot controls.
