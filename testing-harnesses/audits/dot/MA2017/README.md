# MA2017: full local backup restore, bounded grouped pipeline
DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Unlike
LR648 staging, runs complete backup restore to a fresh destination.
Arms alternate order across three reps. Pipeline holds at most four
4 MiB windows, publishes one synced verified pack at a time, and uses
stock for singles or non-improving groups. All 36 restores replayed
every payload with no remote config left in the destination.

| Dense injected delay per GET | Stock median | Candidate median |
| --- | ---: | ---: |
| 0 ms | 129 ms | 168 ms |
| 15 ms | 244 ms | 245 ms |
| 80 ms | 763 ms | 613 ms |

Dense 32→9 GETs every time; singles 8→8 with stock fallback. At 80 ms,
candidate won two pairs and lost one (1,008 vs 760 ms). The median gain
is much smaller than the earlier staging-only result. At no delay every
dense pair lost. This does not qualify a default; if request cost itself
justifies it, a separate opt-in could be tested with bandwidth-limited
and mixed-density holdouts. Backend delay is local and synthetic.

Test-only dispatcher and recipe helpers; no product patch or production
change. Use generator with MA1991's published patch and cursor template
from repo root with the documented directory names, or copy the two
Go tests and apply the included small dispatcher diff to pinned source.
Then run `go test -short -v -run '^TestMA2017CurrentLocalRestoreGrouping$' -count=1`.
