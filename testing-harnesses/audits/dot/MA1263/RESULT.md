# MA1263: bounded close-aware body stays small through a signed PUT

Repeat the separate-process receiver design of MA1252, with the direct
positional reader as an allocation control and the MA1262 body adding
a bounded handoff. All 45 actual native-pack attempts sent one exact
PUT, read the source twice (pre-proof and send), and matched signed
HEAD and complete readback.

| Physical source | Stock client alloc | Direct ReaderAt | Bounded handoff |
|---|---:|---:|---:|
| 918,060 B | 1.016 MB | 90.7 KB | 156.2 KB |
| 5,245,680 B | 5.374 MB | 89.7 KB | 156.2 KB |
| 16,654,860 B | 16.787 MB | 89.7 KB | 155.7 KB |

The handoff adds roughly one 64 KiB slab to direct ReaderAt, preserving
the asymptotically small allocation. Paired median positive-path timing
was below stock on these loopback fixtures, but the smaller two lanes
had slow stock observations and this is not remote production throughput.
No retry, transport-triggered cancellation, or lifetime cutoff claim is
made from a positive signed exchange. Keep safe transport integration
and plans for permanently stalled local reads separate.
