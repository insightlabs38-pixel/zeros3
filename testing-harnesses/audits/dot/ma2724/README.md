# MA2724: Repack dry-run counts are not a physical forecast

Run the existing dry-run and apply on four freshly built stores, use
the same selected packs in both, verify dry-run does not edit pack
bytes, and reopen to check every surviving digest. No engine change.

| Fixture | Estimated → actual new packs | Estimated → actual record copies | Estimated → actual new file bytes |
|---|---:|---:|---:|
| Compressed, logical target controls packing | 1 → 4 | 8 → 8 | 1,064 → 1,304 |
| Small records spread across the three tiers | 1 → 3 | 3 → 3 | 12,956 → 13,116 |
| One live record has a healthy loose copy | 1 → 0 | 1 → 0 | 4,244 → 0 |
| Raw single-tier control | 1 → 1 | 4 → 4 | 17,120 → 17,120 |

The dry-run divides aggregate stored size by the target and does not
perform the actual logical/tier batching or verify alternate copies.
The real path also checks that a copy outside the selected set is
readable. These cases are expected limitations of a cheap estimate,
not loss of stored data. Do not use the draft count alone to size
staging or promise a physical reduction.

A future detailed estimator could share per-tier index planning
and report copy uncertainty separately. It need not change the
existing fast dry-run API or promise exact encoding before apply.
