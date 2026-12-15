# MA3451: sealed optional large-sparse redo quarantine
Pinned DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Keep buffered streaming for dense files or old tails below 8 MiB.
For a physically sparse input, discover extents through an
independent descriptor; errors go back to the original stream.
Same logical range, byte cap, temp publication and later redo
writes. No fixed 64-extent cap that discards useful fragmentation
savings. Alternative to MA3443, not additive.

Seven ordinary/six runtime race groups passed, including an actual
child-process cut with the sparse quarantine already visible and
the original journal untouched. Exact old diagnostic hashes, logical
size, sparse blocks and restored journal/objects matched. Dense and
small fallback/refusal, both Linux artifact hashes and exact forward/
inverse passed. [MA3442](../ma3442/README.md) and
[MA3447](../ma3447/README.md) price the particular ext4 fixtures.
No power-loss or universal storage claim.
