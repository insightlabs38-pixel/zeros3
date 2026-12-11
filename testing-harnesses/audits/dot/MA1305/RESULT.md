# MA1305: validate canonical prune IDs without formatting them

Use the namespace's existing byte-level canonical UUID reader instead
of parsing and formatting each ID. The JSON schema, frame boundaries
and error behavior are unchanged in this test-only variant. Canonical
nil/lowercase IDs and the ordinary uppercase/compact/braced/URN spelling
controls matched the incumbent outcomes exactly.

| IDs per group | Frames | Median allocated B, stock → candidate | Median wall |
|---:|---:|---:|---:|
| 20 | 1 | 5,665 → 4,705 | 8.64 → 8.81 µs |
| 512 | 1 | 151,421 → 126,185 | 137.88 → 141.67 µs |
| 4,096 | 5 | 1,213,342 → 1,017,371 | 1.62 → 1.54 ms |

All 42 paired cells returned identical typed decoded frames. Large
batch allocation fell about 16% and removed roughly one allocation
per version; time was small or mixed. This prices parsing only,
not fsync, apply, replay duration or disk footprint. Qualify the
one-line port through existing durable paths before treating it
as a reusable patch.
