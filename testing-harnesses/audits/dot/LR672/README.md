# LR672: local dictionaries through the actual optimizer and expiry
Test LR668's literal-adjacent rule against the stocked contiguous window
through the optimizer, with identical MA2060 writer reuse across arms.
Five changing member paths, four releases, two alternating pairs per
family (curl/nginx/zstd). Fresh ext4 stores, real optimizer apply,
reclaim/reopen, history prune and reclaim. All 240 signed whole/4 KiB
responses exact, and deep verification passed after pruning in all arms.

| Family | Kept footprint stock → local | After expiry stock → local |
|---|---:|---:|
| curl | 221,184 → 221,184 B | 180,224 → 188,416 B |
| nginx | 135,168 → 135,168 B | 106,496 → 106,496 B |
| zstd | 200,704 → 200,704 B | 155,648 → 155,648 B |

Physical counts are total allocated store files on ext4, identical in each
pair before optimization. Chosen curl objective footprint changed by only
27 logical bytes before pruning but its survivor forecast rose 5,130 B,
and actual retained size rose two blocks (4.55%) after ordinary cleanup.
Nginx CPU improved in both runs (ratios 0.620 and 0.785); curl and zstd pairs
disagreed substantially. The local encoder's ~2× result in LR668 does not
establish a whole-optimizer win. No change to default or optional policy.
