# MA1708 | Guard historical allocation blocks in the GC portfolio

Base DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply the full patch to the base, or the incremental patch to the exact [MA1697](../MA1697/) output; not both. Both reproduced the same tested engine with zero patch fuzz and the existing producer checksum table.

- Avoid the unconditional 512-row staging allocation on sparse overlays: conservatively subtract every pending history overlay row from the base row count. Fall back to the original gather unless the remaining lower bound is at least one block. Use the block collector only for the unobserved offline reachability lane.
- [MA1705](../MA1705/) recorded 105 exact history comparisons. Its 700-key history control allocated 2.912 to 2.719 MB; sparse cases were nearly unchanged. Do not apply the unguarded MA1701 numbers to the guarded portfolio.
- Nineteen focused checks, eighteen race checks, Linux amd64 and arm64. New fixture verifies both the 1,730 retained versions on the blocked path and the pruned 340-key overlay falling back while the old base still has at least 640 rows. Existing signed LIST, GC, producer and snapshot controls pass. No default policy or persisted-format change.
