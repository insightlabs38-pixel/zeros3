# MA1738–1740: separate representation cost from authority-mark state

Baseline engine blob `4eda202b6796f965c3d532772ecff10648ae3a61` (DF77/78). Keep the variants separate: MA1738 marks native pin/delta pieces directly in the binary digest table if no observer is present; MA1739 merges visit flags, presence and depths into one keyed structure; MA1740 discards the heap summary after a completed closure, relative to MA1739.

Seven alternating pairs per arm and fixture. The smaller fixture is B5 (one pin and two deltas), the larger adds 192 distinct 512 KiB windows of the pinned source, stored as authority pins. Every comparison checked digest tables by exact keys and lengths, every other report field, and an exact signed 4 KiB range (84 total). Compare only within the same row; each study ran in its own process.

| Variant | B5 allocated bytes | +192 pins allocated bytes | +192 pins allocations | +192 pins median ms |
|---|---:|---:|---:|---:|
| Binary pieces | 53,000 → 46,688 | 1,620,400 → 1,389,064 | 12,562 → 9,315 | 2.51 → 2.58 |
| Packed state | 53,192 → 51,872 | 1,629,008 → 1,559,696 | 12,562 → 12,511 | 3.50 → 3.39 |
| Short-lived summaries, atop packed state | 52,000 → 51,568 | 1,567,456 → 1,518,136 | 12,511 → 12,305 | 3.25 → 3.39 |

Only direct binary marking is proceeding to standalone review (14% fewer allocated bytes and 26% fewer allocations in the larger fixture; no speed claim). It leaves ordered observer callbacks and representation closures on the old path. The added complexity of the state/lifetime variants did not justify their measured savings.

Reproduce each variant separately with its test-only engine patch against the pinned blob, stock full root tests, and `../tmp/rev0-file0` with SHA-256 `89cf57384bab749827bbd4aaf92f3a4c8b3eabe1661b96247efe368d24b32a7f`. Run the corresponding MA17xx test with `go test -short -v -count=1 -run PATTERN`, not in parallel. Patches include test toggles; none is a production patch.
