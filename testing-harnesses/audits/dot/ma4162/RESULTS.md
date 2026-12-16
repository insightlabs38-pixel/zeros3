# MA4162: real wide footer savings are much smaller than the unused-column model

Two independently regenerated, pinned DuckDB 1.4.2 Parquet fixtures,
real native 384/768 leaf layouts. Exact footer, typed page, whole bytes and
component accounting across all factors in ordinary/race. This is direct
native replay, not a whole signed-server benchmark.

| Actual fixture | 48×512B footer, stock → lazy columns+compressor | Four typed range allocations | Interpretation |
|---|---:|---:|---|
| 384 leaves | 23.97 → 22.58 MB (−5.8%) | 2.10 MB both | no stable elapsed improvement |
| 768 leaves | 32.82 → 30.06 MB (−8.4%) | 2.50 MB both | no stable elapsed improvement |

Whole replay allocations remain virtually identical (47.26 / 8.14 MB).
Targeted lazy setup prevents the unused state, but does not remove the
large authentic footer component read: the current decoder fetches that
component in full even for a 512-byte intersection. MA4142's artificially
wide narrow-footer model did not account for this dominant cost.
Hold default. [MA4176](../ma4176/PLAN.md) isolates cutting only real footer
components using the existing representation format, with typed/whole
controls and exact signed serving.
