# LR879 · An actual long-history cache pack confirms the census

Three.js and Vue were calibration fixtures, with the gate selected
after LR878: group frames up to 4 KiB only when the predicted saving
is at least 25% of the cache and 128 KiB of file blocks. The exact
Three.js case stayed wholly loose (6,062,080 bytes); the possible
327,680-byte reduction was too small proportionally.

The Vue case qualified. Reopened the synced container and checked
all 734 original compressed frames and decoded payloads with
incumbent CRC/key validation. The container allocated 540,672 bytes
as predicted. Adding the unchanged larger frames gives 3,153,920
allocated bytes instead of 5,619,712, a verified 43.9% reduction in
this layout. The experiment did not delete or migrate live cache
entries; actual replacement/concurrency behavior is a separate
test.

No physical-device write or speed claim, and no automatic default.
The workload split supports measuring predicted benefit instead of
using a fixed always-pack rule.
