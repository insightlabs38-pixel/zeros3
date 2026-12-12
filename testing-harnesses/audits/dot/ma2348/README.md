# MA2348: CPU samples inside warm signed offloaded reads

Reprofile the pinned DF82/83 engine without experimental cache toggles. Two release-derived native cold packs, actual signed loopback requests at 1 Gbit/s and eight clients, rotated 4 KiB and whole reads. Each of four profiles covers 64 waves following the first wave; setup and first-wave warming were excluded. All 12,480 signed status/body checks matched, including the unprofiled waves. Profile sample volumes were 1.37–5.17 s of CPU, not timing confidence intervals.

| Scope | nginx lzrcDecode inclusive CPU | zstd lzrcDecode inclusive CPU |
| --- | ---: | ---: |
| Rotated 4 KiB | 56.2% | 75.0% |
| Whole | 47.1% | 57.6% |

The flat cost attributed to inlined rcSel was 10–16%; rcTreeDec and rcLit also appear. These are inclusive/flat attribution for the measured workload only and must not be added together. Less common memcpy and table work should not be selected ahead of hot decode without numerical evidence. Profile-motivated follow-up: test branchless selection alternatives at the existing probability/bit semantics using native exact decoded bytes and the same request replay.

Reproduce via the pinned source, MA2330 generator and released fixture hashes using `bash ma2348/run.sh`. Preserve just the symbolized top tables, not the compiled binary or profile blobs. Raw tests and profile samples were local and the source pin did not change.
