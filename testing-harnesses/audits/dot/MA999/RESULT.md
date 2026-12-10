# MA999: physical executable cache retention and fresh-wide control

Use ten stock Go linker ELF roots and ten Windows assembler PE roots. Within each fixture family a benign fixed-size provenance trailer creates distinct native roots without altering the symbol roster. This isolates cache capacity, not independent software revisions. All 3,360 timed local signed native ranges were exact, including 160 independent fresh 2 MiB controls. Five rotated sets with stock A/A.

| Fixed budget / arm | Native parses per 80 requests | Resident typed roots | Median request allocation | Post-GC heap delta |
| --- | ---: | ---: | ---: | ---: |
| 5 MiB / stock | 80 | 15 | 55.3 MB | 3.35 MB |
| 5 MiB / flat, original charge | 80 | 15 | 49.4 MB | 1.86 MB |
| 5 MiB / flat, row-capacity charge | 20 | 20 | 37.3 MB | 2.41 MB |
| 20 MiB / stock | 20 | 20 | 38.8 MB | 4.55 MB |
| 20 MiB / flat, original charge | 20 | 20 | 37.3 MB | 2.41 MB |

The 80%-load layout fell back on half of the twenty roots. The smaller charge let all roots fit in the constrained diagnostic, even with those fallback roots; with ample capacity it changed declared cost, not residency. The full 96 MiB default is unchanged, and this is a heap delta, not RSS. With the same map implementation the ELF fresh-wide max proxy moved +15% at original charge and −5% with adjusted charge; the medians were essentially flat, so a latency regression is not established or excluded. Next vary occupancy under fixed charge and report exact per-fixture admission. No patch or policy selected.
