# LR472: preserve key order while merging compatible reads

Follow-up to LR471: four arms (individual records, physical-sort merge, key-order merge, and key-order merge gated by eight adjacent samples). The gated arm only considers at least 256 keys and requires six qualifying pairs. Same data and verification per record in each arm, with actual bounded local ReadAt calls and unchanged timestamps in all 288 replays.

| Large page | Individual calls, wall | Key order with sample gate | Gate faster |
|---|---:|---:|---:|
| Lexical, clustered | 1,000 / 1.12 ms | 6 / 0.84 ms | 8/9 |
| Interleaved, clustered | 1,000 / 1.23 ms | 1,000 / 1.23 ms | 4/9 |
| Interleaved, ordinary | 1,000 / 1.25 ms | 1,000 / 1.24 ms | 7/9 |
| Lexical, ordinary | 1,000 / 1.43 ms | 1,000 / 1.18 ms | 6/9 |

Only the lexical clustered lane merged. Timing shifts in the three unchanged I/O controls are noise rather than gains. The useful lane read the same ~93 KB and removed sorting; the small-page gate didn't change call count. This is a warm decoder-only prototype, not a default layout proposal. The next experimental comparison is deliberate key-rank placement within an unchanged maintenance batch, charging the ranking map and keeping current/archived references exact.
