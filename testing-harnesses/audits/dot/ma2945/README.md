# MA2945 · Retire legacy files after their group batch is durable

On exact MA2931, retain the original upfront validation, group
cuts and group fsyncs. After each batch is written, synced and
indexed, retire only the equivalent legacy files for that batch.
Test shard directory sync after every batch and one final sync per
directory. No claim of less peak heap: both retain the frame vector.

| Real ext4 authority subtree | Original peak extra | Batch retirement peak extra | Group syncs | Final-sync dir syncs |
|---|---:|---:|---:|---:|
| Compact | 1.51 MiB | 1.00 MiB | 6 → 6 | 256 → 256 |
| Many-piece | 6.64 MiB | 1.00 MiB | 13 → 13 | 255 → 255 |

Both modes produced exactly the stock final tree and block usage.
For the many-piece lane, final-sync elapsed was 1.03× stock in
five pairs (2/5 lower); syncing per batch was 1.22×. The compact
lane favored both candidate modes, but the scoped selection is for
physical headroom, not a blanket speed claim. No claim about device
write traffic, global free-space admission or power loss.

An arranged ordinary error after one completed batch left a mixed
old/new state readable by the existing handle and by a fresh
handle. A rerun converged to the same completed groups. All 480
signed ranges and tomb behavior matched. MA2948 qualifies the
final-sync candidate and adds abrupt process-death controls.
Repro: `bash ma2945/run.sh`.
