# MA2276: Short-path native graph holdout for lazy leaf paths
On integrated DF82/DF83, use 6,144 live keys, real prior versions and
prune, and explicitly require the active graph delta mark. The source
tree is under a 17-byte root on tmpfs, not the prior longer ext4
workspace path. Two identical stock labels plus the MA2273 candidate,
nine rotations in each case. All 81 ordered read-only candidate lists
and metadata (including byte sizes) identical. No fixture files were
deleted by the measured walk.

| Native case | Candidates | Candidate CPU vs stock A / B | Candidate allocated bytes vs A / B |
|--|--:|--:|--:|
| Quiet graph | 0 | 0.762× / 0.800× | 0.780× / 0.778× |
| Expired / unbounded in fixture | 1024 | 0.919× / 0.895× | 0.818× / 0.818× |
| Same expired store, budget 32 | 32 | 0.871× / 0.957× | 0.973× / 0.973× |

The tightly bounded case has a larger A/A uncertainty and less work
to remove. In all cases bytes favored the candidate across both control
labels in all nine pairs. This supports the limited path-allocation
mechanism on actual graph marks; it is not ext4 traffic, physical reclaim
or a whole-maintenance timing. MA2277 tests the same graph geometry on ext4.
