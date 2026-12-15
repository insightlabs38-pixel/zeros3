# Clean prefix worker scratch only
Qualify the default sequential prefix background path after
MA3576 independently measures its raw/encoded packed data
benefit. Leave parallel assembly and the alternative reader
for separate qualification. Enable scratch for multi-record
parts at or above 2 MiB only, clear it on a later small part,
keep the same verified reads, SHA states and invalidation.
Require actual signed part replacement and completion,
exact prefix SHA before and after replacement, partial and
whole reads across reopen for genuinely loose/raw/compressed
parts, existing DF78 races/replay, both Linux builds, exact
producer and reversible patch. No latency generalization.
