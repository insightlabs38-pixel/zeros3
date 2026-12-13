# MA2690: reuse delta classification when dispatching bundle records

One exact merge now produces counts plus a read-only membership bitmap.
An all-reused changes-only delta has no records to dispatch. The older
full-target format still emits every base reference in the same order.
Apply on the exact MA2683 engine, independent of MA2687. No format change.

Native 524,288-entry classifier, five-run median:

| Chunks in base | Old two passes | One pass |
|---|---:|---:|
| 0% | 16.74 ms | 8.04 ms |
| 50% | 18.05 ms | 10.12 ms |
| 100% | 22.15 ms | 10.46 ms |

Membership allocation fell 524,288→65,536 B in every lane. Timings are
only classification, not full export. All 16 actual curl output cases
were byte-identical with identical stats: self, unchanged new snapshot,
partial overlap and separate bucket; both formats and compression modes.
Contradictory length rejection matched, and all three focused checks and
their race counterparts passed (including canonical and lifecycle tests).
