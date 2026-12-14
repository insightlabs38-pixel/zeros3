# MA2928 · Qualify proportional membership for native authority regroup

MA2924 eliminated two complete deciding/live maps on grouped-only
maintenance and held the shape through actual sparse and dense
legacy layouts. This clean patch uses direct membership probes for
small legacy input, one full deciding map for dense input, and
no maps when there are no legacy files. Existing enclosing
refresh, shard listing, migration, filesystem sync and validation
stay intact.

Gate against exact MA2909. Reproduce physical trees and reports in
all three real ext4 cohorts. Extend with a real tomb shadowing a
loose record, with no stale record resurfacing. Run signed,
reader lifecycle/fault and producer tests, normal/race, and both
Linux builds. Full patch is DF91 plus the qualified MA2909 bundle;
the incremental one targets MA2909 directly.
