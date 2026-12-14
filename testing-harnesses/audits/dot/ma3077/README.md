# MA3077 · Cold same-page holdout for the LIST lock patch

Across 756 signed cold LIST pages (plus 126 under race), all output
was exactly identical. A synthetic 2 ms delay was applied to the
first page's cold read, followed by the normal real page check.
With 16 concurrent readers, stock read and verified once, split
capture without coalescing did it 16 times, and the narrow same-page
fence restored one checked read. At four readers the corresponding
counts were 1/4/1. The zero-delay lane usually read once without
coalescing but occasionally repeated the read.

The result is resource duplication, not a production latency estimate.
The experimental fence is only for one diagnosed page. Keep MA3075
as a qualified stand-alone patch, not the broad default. MA3079
compares practical bounded fences, distinct-page contention and
the semantics of a failed fill before wider use.
