# MA262: decode binary serving manifests into their final owned arrays

**EFFECTIVE for cold binary serving-cache loads.** On closed DF46 + MA252, the native binary decoder first materialized each digest as a hex string, then the serving constructor decoded it straight back into bytes. The selected path keeps the existing binary decoder and checks every field, row length and chunk-list identity. It writes the exact digest bytes and cumulative offsets directly into owned final arrays. The outer authoritative SHA check is unchanged. Canonical JSON takes its old path before the binary dispatch. No format, defaults, cache lifetime, fetch policy, or retained array geometry change.

| Binary rows / layout | Old → exact cumulative heap | Exact wall / old | A/A |
|---|---:|---:|---:|
| 1 packed | 145→116 kB | .879× | .963× |
| 32 packed | 726→310 kB | .574× | 1.055× |
| 512 packed | 9.59→3.25 MB | .372× | 1.056× |
| 16,384 direct UUID | 26.22→8.78 MB | .321× | .954× |

Exact cold-loader panels keep native ext4 reads and full SHA, use nine rotating paired rounds, and compare all served fields/offsets before timing. The early-dispatch precursor independently gave .413/.343× at 512/16,384, then .425/.282× on a different CPU pair. The selected dispatch follows the canonical JSON fast path because two early-dispatch runs disagreed on the timing of tiny JSON cells. Selected JSON controls had no material heap increase beyond noise; small-cell timing A/A varied. Tests confirm canonical field layout and short-read error equivalence, cache-owned outputs, mixed JSON/binary reopen and bundle, historical format refusal, exact normal/race coverage and unchanged DF45 producer identity. The buffer never escapes by alias.

Costs are temporary allocation and local cold load. They are not retained-cache RSS, network GET latency, or throughput claims. MA263 tests geometry and MA264 tests metadata-only reads as separate follow-ups.
