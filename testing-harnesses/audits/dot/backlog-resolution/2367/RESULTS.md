# Accepted independent patch #509: append-owned consumer JSONL encoder
Exact DF231 native normal, race, producer identity and replay all exit 0. Final engine blob 3f3c5c1f2525438315c0ea1b976f4c6e781539b8, SHA256 5400c2c829e28eeca3c68862519cc296c78b3b51f12dbc8a1fd1bf2f23ad37db. This independently supersedes held 2356 bytes.Buffer variant; no additional acceptance for2356.

One stdlib encoder per shard writes into the same append-grown private backing as original marshaling, maintaining newline/escaping/error semantics and avoiding separate row results. Actual canonical small/large Django data output, duplicate/unsupported/error and native signed full consumer/replay confirmed as in test. Normal and race median total allocations across panels:

| Cohort/shards | Normal old → new | Race old → new |
|---|---:|---:|
| small/16 | 13,313,832 → 11,550,784 | 15,149,496 → 13,390,680 |
| small/256 | 9,459,688 → 7,707,632 | 11,453,992 → 9,681,440 |
| large/16 | 114,667,656 → 105,855,280 | 123,334,536 → 114,596,032 |
| large/256 | 103,674,232 → 94,565,632 | 112,648,936 → 103,332,192 |

Large cohort 5,290 entries, exact 4,428,656 bytes. Stable 7.1–18.5% allocation reductions across all controlled arms, unlike held Buffer variant. Timing variable; no latency or peak memory claim. No format or retention change.
