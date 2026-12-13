# LR747: read-slot lifetime ceiling for whole verification

Use the exact official DF87 planner, not a new reuse heuristic. For
each native read, count when its prefetch window could first claim it
and the last scheduler event referencing it. Include same-event
claim/free overlap. Compare the old metadata arrays with a hypothetical
4-byte read→slot table plus slots allocated to the resulting envelope.
Use authentic curl/CMake reference histories, a controlled alias panel
and disjoint shards derived from those rosters. Validate exact planner
uses and interval closure. The byte envelope is a logical scheduling
bound, not RSS, disk I/O or a validated replacement executor. Do not
change proof or early error behavior.

The inherited scanner mode names are literal tool arguments:
`plain` scans the compressed release bytes as stored, while `gzip`
first inflates the archive and scans the original tar. Historical
LR737 reference objects are reused exactly. In that existing verified
trace the stored curl archives have 414 references and reads even at
64 MiB, so the one-use branch is relevant to a real sequence, not
only to a synthetic disjoint control.

Result: 160 rows from the official planner matched all use counts.
With eight workers and 64 MiB cache, the stored curl history had 414
reads and at most 17 concurrent logical read intervals. The distinct
curl shard lane was 39,744 reads and the same 17. Other raw-tar lanes
show that reused plans can also have a small live envelope, but a full
read-to-slot assignment is still only hypothetical. The one-use ring
can avoid a mapping entirely; by copying and clearing the current
consumer's slot before advancing the claim window it needs only 16
addressable slots for eight workers. This does not eliminate transient
consumer-held bytes; native correctness is a separate check.
