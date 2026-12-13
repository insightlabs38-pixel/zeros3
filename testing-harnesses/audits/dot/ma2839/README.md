# MA2839: compact rows did not consistently speed locator formation

Both row widths passed the same CRC, extent and exact duplicate
proof, decoded the original native entries, and produced the same
native locator locations. The timed check used a common in-memory
kernel before optionally building the actual locator. It did not
time file I/O or the production scanner end to end.

| Pack rows | Layout CPU | Layout + locator CPU | Allocation |
|---|---:|---:|---:|
| 4,096 | 1.104× | 1.077× | unchanged |
| 210,434 | 1.001× | 0.927× | unchanged |

The large locator arm improved in five of six pairs but the small
pack moved the other way. Reducing stored index bytes did not reduce
the engine's retained locator rows. No general build-time or memory
claim. [MA2840](../ma2840/PLAN.md) tests the direct-to-locator path,
since real inventory loading does not construct this intermediate
entry list. [Paired results](raw/summary.json).
