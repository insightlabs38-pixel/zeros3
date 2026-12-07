# MA303: Render ListParts without reflecting over a second row table

**Selected on the audit overlay.** The fixed ListParts wire schema is written
to the existing-sized streaming buffer. Standard XML text escaping, timestamp
and field ordering, marker presence, page selection, and status are unchanged.
The existing Part map and its consistency lock have no changes.

Matched component timing (seven rotations; stock A / candidate / stock A / stock
with pre-sized row table). This measures output assembly/emission into a counting
writer, not handler time or network transfer.

| Rows | Candidate / A time | A / A | Pre-size / A | Allocated bytes A → candidate |
|---:|---:|---:|---:|---:|
| 0 | .564 | 1.064 | 1.051 | 4,628 → 4,272 |
| 1 | .349 | .865 | .948 | 4,952 → 4,272 |
| 12 | .226 | .921 | 1.012 | 7,401 → 4,273 |
| 100 | .228 | .974 | .844 | 28,540 → 4,284 |
| 1,000 | .229 | 1.064 | .883 | 214,243 → 4,291 |

At 1,000 rows pre-sizing retained 141,203 B/op; the selected encoder made about
seven allocations per response across page sizes. The first preview still
allocated a byte conversion per ETag; the final path uses one fixed scratch for
ordinary ETags, with generic escaping retained on long values.

900 generated exact XML/status/content-type cases include long strings, Unicode,
control bytes, non-UTC dates and markers. Seven signed route shapes include full
sparse pages and late markers through a large native part map. Existing actual
upload/overwrite, invalid-query and restart-pagination tests pass normal/race.
