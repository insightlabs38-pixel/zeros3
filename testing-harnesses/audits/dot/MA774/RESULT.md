# MA774: Normal-GC checkpoint follow-up — HOLD

Recreated native fixtures from MA772. GOGC=72, fixed two Ps, 24 opens per checkpoint arm and eight per replay arm, nine alternating rounds. Exact current roots, bucket counts and archived histories matched replay. Lower allocation count held, but did not produce a clear end-to-end improvement at the original threshold.

| Native open | Tally CPU / allocations | Tally+fusion CPU / allocations | Tally+fusion bytes |
|---|---|---|---:|
| One bucket | 0.930 / 0.250 | 0.948 / 0.241 | 0.988 |
| 32 buckets | 0.964 / 0.286 | 0.940 / 0.276 | 0.982 |
| History-heavy | 1.026 / 0.313 | 0.975 / 0.278 | 0.985 |
| Replay control | — | 0.987 / 1.000 | 1.000 |

Median automatic GC count was 23 for every 24-open checkpoint lane and seven for every eight-open control. Pause measurements varied in both directions; don't translate object counts into GC or wall-time benefits. No mode reached 8% CPU or 5% allocated-byte savings in two shapes. Keep both MA772 and MA774 as negative evidence, not a patch. See [LR371](../LR371/RESULT.md) for compiler/runtime reasoning.
