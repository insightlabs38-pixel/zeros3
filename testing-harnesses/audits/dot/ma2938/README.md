# MA2938 · Qualified large-list-only authority reachability fence

Reuse MA2929's sorted roster in reachability when it contains at
least 4,096 exact digests. One 257-entry fence narrows the exact
search and avoids rebuilding/sorting an equivalent table.
Small lists still use the original map and report path. No new
format, probabilistic membership, or change to fault/legacy rules.

The standalone one-stamp patch based on closed DF91 includes
MA2929. Each normal/race pass checked 108 exact signed reads, a
derived live/orphan roster on three native ext4 inventories, delta
and base retention, full-vs-incremental graph parity, concurrency,
legacy, producer identity and default grouping. All nine focused
groups passed in both modes and both Linux architectures built.

[MA2935](../ma2935/README.md) is the paired full-scan performance
source: 6.9–7.6% less allocation and 18–20% less CPU on the two
large warm rosters; the lean case did not justify switching.
Not a Verify or Repack speed claim. Do not stack the source stamps
with a different standalone bundle. Reproduce with `bash ma2938/run.sh`.
