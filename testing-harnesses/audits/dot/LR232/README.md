# LR232: trace-adaptive basis partitions under a fixed member count

[RubikFS](https://www.usenix.org/system/files/fast26-huang.pdf) motivated testing whether chunks often fetched together should share a larger read unit. Divide each exact release basis into 8 KiB atoms. Collect the touched atoms for 64 requests (75% in the first fifth of the target). A dynamic program partitions consecutive atoms into pieces of at most 64 KiB, with exactly the same member count as uniform 32 KiB. Minimize source bytes plus 0, 8 KiB or 32 KiB equivalents per verified piece fetched. Each candidate and fixed control is recompiled, packed and checked whole, then tested on three independent 64-request samples: matching hotspot, uniform, and a hotspot moved to the last fifth.

| Family and variant | Shared packed bytes | 4 KiB p95, matching hotspot | Uniform p95 | Moved-hotspot p95 |
|---|---:|---:|---:|---:|
| Lua fixed 32 KiB | 442,368 | 131,072 | 131,072 | 131,072 |
| Lua trained, 8 KiB/fetch | 442,368 | 106,496 | 163,840 | 95,804 |
| Lua fixed 8 KiB | 446,464 | 81,920 | 98,304 | 81,920 |
| nginx fixed 32 KiB | 1,355,776 | 163,840 | 294,912 | 229,376 |
| nginx trained, 8 KiB/fetch | 1,355,776 | 155,648 | 294,912 | 294,912 |
| nginx fixed 8 KiB | 1,376,256 | 90,112 | 106,496 | 106,496 |

All entries are requested logical source bytes, not latency/I/O. Training cut matching-hotspot mean work ~28% for Lua and ~26% for nginx versus equal-cardinality uniform 32 KiB. It nonetheless worsened a held-out p95 in each family: Lua uniform +25%, nginx moved hotspot +29%. Higher fetch penalties did not make the trained partition robust. Uniform 8 KiB has a much stronger byte tail on these samples but increases the number of lookups (nginx uniform mean 7.70 vs 4.48; Lua 8.44 vs 3.52) and adds real metadata. Keep fixed layouts as the primary comparison, not telemetry-driven persistent rewriting. Workload distributions are seeded simulation of hotspot drift on authentic release recipes; they are not customer traces.

Reproduce on the MA443 overlay with LR222 and LR220 helpers, exact original archives, and the included native test, `LR222_INPUT=… go test -count=1 -run '^TestLR232TracePartition$' -v`. The timing/CPU question remains separate.
