# MA1599: combined short-run stream workspace on DF73/74

Pinned base `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Use this patch](stream-short-workspace-df7374.patch) instead of
stacking with the independently qualified [MA1596](../MA1596/RESULT.md).
Includes MA1596 planning reuse, and lazily gives a task its own
reader and inline result/error vectors only for up to four records.
Longer runs retain their original reader path. No shared scratch,
new format, read/verification shortcut, or concurrency policy change.

[MA1598](../MA1598/RESULT.md) measured 13.6% fewer counted allocations
on independent fragmented streams versus MA1596 alone; contiguous
controls did not enter the new short path. No response-time claim.
Production qualification: four normal and three race tests, each
with 16 exact signed fragmented/contiguous responses, plus existing
close/idempotent EOF, pipeline admission and serial fallback.
Both Linux builds, zero-fuzz application and exact producer source
seal with unchanged producer checksum table.
