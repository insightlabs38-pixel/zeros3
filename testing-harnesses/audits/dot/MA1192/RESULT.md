# MA1192: all-or-nothing prefetch admission has a revisit penalty

**Decision: reject the guard as a blanket default.** Official Pingora
and zlib inputs, fixed 2/3 MiB caps, 876 exact signed responses after
engine reopen and all deep checks. Different archive family confirms
the original peer benefit, but returns to the scanned archive need
a different tradeoff.

| Return pattern | Change in total read bytes with guard, 2 MiB | At 3 MiB |
|---|---:|---:|
| Revisit warm zlib peer | −557,056 | −557,056 |
| Revisit Pingora prefix | +442,368 | +442,368 |
| Revisit Pingora tail | −486,743 | +201,385 |

At both caps the stock prefix is already resident; preventing *all*
oversize prefetch persistence forces it onto the wire on the first
revisit. The guard preserves 34 existing peer hits, and at 2 MiB
makes the tail's second pass disk-resident instead of fetching again.
Its settled footprint after the whole scan is ~594 KB instead of
2.08/3.13 MB; this is not an equal realized-cache-capacity comparison.
Do not ignore the negative lanes or infer WAN latency. A bounded
partial admission comparison can test whether unused room buys both
peer persistence and some same-archive re-use.
