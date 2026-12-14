# MA3071 · Byte/string comparator matrix for the paged namespace

DF94 uses a scalar comparator for directory search, restart search, merged
rows and start-after. Compare the current function extracted literally from
the pinned engine with Go byte/string comparison and a length-gated hybrid.
Check arbitrary bytes, embedded namespace NULs, malformed UTF-8, signs and
prefix ordering. Use exact equality; never assume input is valid text.

Separate early mismatch, ordinary component prefixes, long common prefixes,
and almost-always-equal probes. Benchmark equal function-call shape and
track allocations; this is an isolated kernel, not storage or LIST timing.
Advance only the form that does not regress relevant short/early probes, and
confirm it on actual namespace lookup and LIST before selecting a patch.
