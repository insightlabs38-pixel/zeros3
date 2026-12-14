# MA2880 — Qualified buffered metadata for large locator runs

Independent clean candidate on top of the sealed dense fence.
Uses bounded borrowed metadata views only for runs of at least
65,536 rows, preserving small-run behavior. Verifies the original
CRC32C and row/bucket/pack checks, then reserves the exact pack
table length. No worker or serialized-format change.

Nine native groups passed normally and under race, including
the default-threshold 1,114,112-row inventory, signed ranges,
copied large-run checksum refusal, cross-tier/split-run binding,
and producer identity. The raw pack tree and all 24 signed reads
matched in each suite. Both Linux builds passed, and both patch
forms reproduced the same engine state with no fuzz.

[Full patch against the original research pin](sealed-dense-locator-with-buffered-open.patch)
or [increment against exact MA2864](sealed-incremental-buffered-open.patch).
Use one, not both. [MA2876](../ma2876/README.md) measured about 24%
less complete-reopen allocation in the applied experiment.
