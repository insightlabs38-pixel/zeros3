# MA3176 · The curl materializer re-reads raw records, not compressed scratch

Both independently observed 26,040,320-byte materializations matched
the original release body. Each performed 479 successful local packed
reads, all raw. The exact 214 distinct records totaled 26.20 MB, while
the actual reads totaled 63.43 MB of record payload: 37.23 MB was
repeat reads of an already previously observed record.

A simple completed-read sequence replay estimates 6.0 MB, 18.15 MB
and 26.9–27.1 MB avoidable repeat storage reads with modeled 8, 12
and 16 MiB caches respectively. This excludes real concurrent flights
and only describes the observed read stream; it is not a new cache-hit
measurement. In particular the 8 MiB replay is not an additional
proven saving at the incumbent cap.

This workload cannot benefit from compressed-input scratch. Test only
background request-local reuse with no serving-cache fills, and report
its actual high water and physical checked reads separately ([MA3180](../ma3180/PLAN.md)).
