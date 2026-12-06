# MA106: exact streaming DEX component emission

**EFFECTIVE for allocation.** A privately allocated final envelope receives the payload directly. Accumulator buffers are reused only when small, and section item arrays are reserved from their existing checked geometry. Components retain independent backing bytes. No difference in exact wire, chosen cuts, output reconstruction, or underlying physical read ranges.

| Native encode | Baseline allocated | Candidate allocated | Allocations/op before→after |
|---|---:|---:|---:|
| Loop main | 105.06 MB | 80.24 MB | 33,285→3,988 |
| Calendar 24 main | 62.41 MB | 46.41 MB | 33,487→3,271 |
| AntennaPod 3.13.0 | 98.80 MB | 73.04 MB | 35,029→3,715 |
| KISS 229 secondary | 4.62 MB | 3.82 MB | 2,944→678 |

Independent controls found Loop −8.40 MB from direct payload fill, −7.70 MB from accumulator reuse and −8.72 MB from section reservation, with different allocation signatures. Keep each source experiment reproducible rather than infer the effect of a single patch. The separate masked-window cursor passed 49,152 exact ordered/random/rewound controls and preserved read traces, but did not show a reliable whole-encode benefit across all fixtures; it is not in the candidate.

Final exactness matched 96 native cases, 24 normal and interrupted caller/source traces on four real DEX shapes, and 40 direct component length or header cases. Each retained sink byte array still matched its original emitted digest after encoding. Accumulator caps do not describe RSS. Native timing is local only and includes no HTTP or disk-backed throughput guarantee. [Method](METHOD.md) · [Reproduce](REPRODUCE.md).

Confirmation medians were Loop 468→451 ms, Calendar 272→250 ms, and AntennaPod 489→400 ms. Individual run ranges overlap, and the exploratory matrix had large shared-host outliers. These timings are descriptive; the adoption case is deterministic allocation reduction.

The scoped managed root suite, race-enabled fidelity subset, standalone vet and single-file executable build passed.
