# LR314: aligning data pays physical blocks only when checksum blocks are shared

**Verdict: PROMISING physical geometry; do not promote a cache format.** Actual sparse files with 4 KiB filesystem allocation, 16 KiB payloads and the same eight-byte trailer budget were written, closed and reopened. All 18,020 checked page reads were exact, including a short final page and checks that absent slots were not present. Inline controls preserve actual native placement; the prototype uses IEEE CRC32 instead of native Castagnoli only to isolate placement. Column percentages below use actual allocated bytes, including extent overhead.

| Shape | Aligned stripe of 256 pages vs inline |
|---|---:|
| Dense | +0.05% |
| Every other page | −19.83% |
| Four spaced pages per 64 | −18.74% |
| One page per 64 in one sparse object | −14.98% |
| One page per separate object | 0% |
| Uniform generated sparse | −17.67% |
| Public artifact IDs mapped to synthetic page IDs | −19.35% |

Each aligned read/write needs two explicit calls versus one. This run does not establish latency overhead, metadata read-cache viability, realistic sampling fractions, or safety of an engine transition. [LR315](../LR315/PLAN.md) captures actual cache pages from exact remote archive runs to distinguish those cases. Do not reuse v1 files under a new layout or relax native integrity checks.
