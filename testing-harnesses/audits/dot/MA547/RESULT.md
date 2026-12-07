# MA547: the payload pass is a better target than structural validation

Two actual immutable V4 generations, built from release keys through ordinary puts with retained overwrites, two buckets and object/history pages, then reopened. Current selected MA541. Measure single-process CPU independently per warm phase, not physical-cold time; six cycles of 24 checks per phase. Neither fixture passes the 20% structural-only gate.

| Real fixture | Total rows | Full native check CPU | Structural in-memory CPU | Payload in-memory CPU |
| --- | ---: | ---: | ---: | ---: |
| curl 8.21 | 11,494 | 1.841 ms | 0.317 ms (17%) | 1.291 ms (70%) |
| nginx 1.28.3 | 1,334 | 0.277 ms | 0.037 ms (13%) | 0.140 ms (51%) |

In the payload walk, actual fully reconstructed key data represents 531,293 vs 89,252 suffix bytes for curl, and 70,421 vs 16,224 for nginx. Those are logical bytes, not the allocated heap or a profile attribution. History's payload pass does not use object-key bytes after CRC/order/structure validation; object payload pass needs only the bucket name. [MA551](../MA551/PLAN.md) isolates that second materialization, keeping every existing validation step and the same wire.
