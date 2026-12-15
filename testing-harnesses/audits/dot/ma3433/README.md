# MA3433: sealed owner redo contiguous preflight
Standalone DF104/105 patch on `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
Every present frame is compared. Only complete adjacent intervals
share up to a 128 KiB window; sparse intervals still read directly.
After one failed wide read this pass stays on exact per-unit reads.
First mismatch/read error, sealed-boundary rejection, whole journal
proof before mutation, quarantine and last write/sync are unchanged.

Seven ordinary/six runtime race groups passed, including exact early
error/no-gap controls, real lost/torn journal, gap refusal, ordered
publication and shared views. Both Linux architecture builds and
exact forward/inverse passed. The independent [MA3429](../ma3429/README.md)
holdout measured 4,096→4 or →180 reads in dense and periodic gaps,
same bytes. [MA3437](../ma3437/README.md) adds 11 actual process cuts
per lane against this exact stamped source, all passed.
