# MA1228: native bounded preparation for a replayable remote upload

**Advance a transport correctness trial.** Both Go paths consumed
exactly two passes (65,626,390 source bytes) over the same immutable
extents plus trailer. At 4 and 16 MiB part geometry, whole/part
digests, total bytes and final partial cut matched. No network,
publisher, credential or receipt semantics were exercised here.

| Part geometry | Native cumulative preparation allocation | Paired CPU ratio |
|---|---:|---:|
| 4 MiB | 32.85 MB → 67.6 KB | 0.849× |
| 16 MiB | 32.85 MB → 66.2 KB | 0.767× |

All six pairs improved allocation in both lanes. The 4 MiB CPU range
crossed parity; 16 MiB CPU improved in all six, with wide variance.
This is client-only local preparation, not full upload time or peak
process RSS. Preserve existing signed protocol, reader lifetime,
ordered completion and read-back proof in a controlled transport
trial before a production patch.
