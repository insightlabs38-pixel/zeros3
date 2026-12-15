# MA3398: qualify owning small verified components on DF104/105

MA3384's paired stage price avoided 5.24 MB of allocation for 20
verified 256 KiB components across flushes. The loose control
did not show an equivalent gain. The production shape accepts
ownership only from the import closure's fresh, verified buffer,
leaving ordinary segment callers, loose fallback, full digest
verification, publication order, and fault results intact.
Use native signed import, restart/cut controls, and generic caller
copy semantics. Measure no additional whole-import latency here.

## Verified DF104/105 patch
Eight ordinary and eight race groups passed. A generic caller
mutating its own input after Put could not change the copied
record; owned verified components survived a real group flush
and reopen. The existing signed import single-barrier, faults,
and all eleven import process-cut cases passed in both modes.
Other bulk sinks remained exact. Linux amd64/arm64 builds and
zero-fuzz forward/inverse passed. MA3384 allocation cost is
isolated staging, not a claim for end-to-end import latency.
