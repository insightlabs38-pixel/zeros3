# MA2744: reduce native framed group append allocation

64 balanced native runs (two fixtures, four modes, eight blocks).
All group files, deciding metadata/tombstones and reopen hashes
were identical per fixture. One fixture includes a legal frame
larger than its target group; the other rolls 11 ordinary groups.

| Fixture | Stock allocation | Presize + reuse | Paired elapsed ratio | Paired CPU ratio |
|---|---:|---:|---:|---:|
| 384 records / 48 KiB target | 2.24 MB | 0.327 MB | 0.387 | 0.353 |
| 2,304 records / 256 KiB target | 14.02 MB | 1.70 MB | 0.407 | 0.312 |

Reuse alone and presizing alone both save allocation. Their
combination wins every allocation pair and the greatest savings
on the 11-group fixture. Timing includes real group writes/index
application, not fixture generation or reopen. This was a native
metadata-record test, not a claim about signed S3 object latency.
Prepare the combined implementation independently with full B9
object-lifecycle, race and producer checks.
