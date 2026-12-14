# MA2924 · Size regroup decisions to actual loose authority files

Default non-dry-run pack Repack calls agCompact(true). Its regroup
phase enumerates loose legacy files, then materializes both complete
grouped live and deciding maps even when the loose list is empty.
Only membership for an existing loose file is ever used.

Compare existing behavior with an empty shortcut, direct checked
memberships for sparse input, and one full deciding map for denser
input. Keep the existing caller refresh, physical reads, tomb
semantics, canonical filenames, migration and syncing. No change
to authority grouping, storage format or object visibility.

Exercise the public group work used by Repack, against the exact
MA2909 bundle on three real ext4 cohorts: all grouped, mixed sparse
legacy/shadowing, and 8,192 valid stale loose files. Compare exact
reported migration/removal, group bytes, authority absence/presence
and signed ranges. Timed scope is the complete group-maintenance
component, not whole Repack or rewrite storage.
