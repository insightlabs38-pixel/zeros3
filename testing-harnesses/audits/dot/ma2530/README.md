# MA2530: signed two-stage planning pilot, not a protocol change

Use the exact existing MA2522 binary. The test-only pilot asks for the
complete existing equivalence identity on both peers, then takes the
unchanged full planner only for unresolved entries. That charges a
second source and destination describe, not just a hypothetical extra
request. No upload or commit in the pilot. Compare exact skipped keys,
commit requests and missing payload lists against the stock plan.
Use two real release arches, 25%, 75% and 100% equivalent cohorts, and
per-peer 5 MiB/s service with 7/25 ms per response. The experiment does
not yet provide published skip accounting or establish source mutation
behavior for a production path.

Result: all 72 plans matched exact skipped keys, commit requests and
needed chunks. At 7 ms with 75% equivalent keys the pilot was faster
on both cohorts (curl ~47→27 ms, CMake ~97–101→41 ms). At 25 ms and
75%, it regressed curl (~66–73→86 ms) and still helped CMake (~112–114→76
ms). At 100% it never made a second describe and improved all measured
lanes, but the 25%-hit lanes were mixed or negative. These results argue
against an unconditional second-stage path. Investigate one-round
compression and actual source-identity accounting separately.
