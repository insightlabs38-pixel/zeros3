# MA2344: clean optional remote reader bundle

Three independently qualified changes apply together on exact DF82/83 pin `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`: the compact verified directory (MA2332), constant-time exact LRU (MA2340), and bounded one-choice span borrowing (MA2334). Sidecar and pack layouts, digest validation, and whole-read priority are preserved. The separate output-arena writer (MA2347) is not included.

Clean engine `0b68af0fa05b9679a3856c9a5590f20f5c187fa4` passed nine focused tests, four race tests, producer stamp verification, exact reapplication and Linux amd64/arm64 builds. Focused paths cover native and raw offloaded spans, cache restart/eviction, canonical index parse, and the signed offload/recall/collect lifecycle. No full suite or ARM execution is claimed.

Use the standalone patches if evaluating only one change. MA2343 and MA2346 measured composition separately; these results do not justify adding independent speedups. The larger apparent first-wave whole-read cost on one fixture did not reproduce.
 
Reproduce using `bash ma2344/run.sh` after the pinned recovery and preceding MA2343/MA2346 experiments; it uses the generators and tests published with MA2332/MA2334/MA2340.
