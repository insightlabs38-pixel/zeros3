# MA3664: narrow cursor for verified uncoded delta literals

DF106 sparse range execution remembers an operation boundary,
not the already checked header. Sequential subreads within
one long literal re-read and parse its first piece, disturbing
the last-piece hit for the actual bytes. Capture only checked
literal offset/span in the per-body request cursor; keep
each payload read authenticated, including after seeks and
on error. Independently test same/adjacent piece-ordinal fast
path. No change to persisted format, whole decode, checks,
or lifetime across requests. Compare two stocks and separate
arms on real registered pieces, narrow, sequential, nearby,
reverse, one-shot control and mixed-copy/nested regressions.
