# LR910: adjacent payload grouping saves calls, not CAS work

Actual DF103 JSON and relocation LZRC envelopes passed ordinary
and race, including isolated ranges, complete bodies, a
no-LZRC control, and forced group-failure demand fallback.

| Family / shape | Prefetch envelope calls, separate → grouped | CAS fetches, unchanged | CAS bytes, unchanged |
|---|---:|---:|---:|
| JSON whole | 8 → 1 | 53 | 1,060,771 |
| JSON ranged | 4 → 1 | 27 | 550,967 |
| Relocation whole | 5 → 1 | 11 | 654,167 |
| Relocation ranged | 4 → 1 | 9 | 636,688 |

CAS counters cover the authorized reconstruction after opening
the envelope, not physical filesystem reads or network traffic.
Grouping fetched no extra bytes, but neither piece work nor
storage bytes improved on these examples. No default. The
[resident-buffer trial](../ma3360/PLAN.md) instead tests avoiding
copies when the verified source bytes are already available.
