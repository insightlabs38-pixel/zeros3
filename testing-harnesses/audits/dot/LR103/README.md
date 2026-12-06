# LR103: Loose multipart chunks using the same owned packed scratch

A multipart reader with MA165 scratch still allocates a new buffer for
every loose CAS chunk. Compare original os.ReadFile, a bounded read with
one-byte lookahead, and the same bounded read preceded by a stat guard.
Both arms use the expected chunk length for capacity only; if the file
extends beyond the hint, the code reads the full file through the existing
slow path. Short files and the ordinary missing-file errors remain the same.

| Native fixture | Baseline → no-stat allocation | Paired time |
|---|---:|---:|
| Loose random (0 packed / 240 source chunks) | 18,108,232 → 1,246,400 B | 0.903× |
| Loose periodic | 17,327,152 → 881,496 B | 0.885× |
| Loose repeated | 17,955,192 → 505,320 B | 0.866× |
| Mixed 81 packed / 76 loose | 6,746,288 → 1,208,944 B | 0.880× |
| Loose random, 24 MiB soft heap | 17,608,744 → 1,246,144 B | 0.556× |
| Six simultaneous loose completions, 48 MiB soft heap | 69,535,636 → 6,613,044 B | 0.774× |

The stat alternative was slightly slower for the three single-caller P4
fixtures (0.936×/0.905×/0.886×), and about even with no-stat under six
callers (0.768×). Mixed stat allocated less in this run. Neither arm adds
a cache or changes canonical refs, object SHA, ETag, or loose/pack order.
The held tests stream bytes back to independently computed SHA.

**Preserve the no-stat path as a preview, not a default.** MA166 should
verify the exact same fallback on source loss, held native formats, and
mixed buffer ownership before selecting it. Numbers are within-rep
ratios, not production latency claims.
