# MA2892 — Deduplicate adjacent superseded-group membership

On closed DF91, the older list stores a group sequence for every
superseded frame, but its consumers only test group membership
or remove every occurrence of a reclaimed group. Drop adjacent
duplicate sequence IDs after the original live-byte subtraction;
do not infer ordering for arbitrary distinct IDs. This is an
in-memory representation only.

Drive repeated real pin publications for 64 keys across default
one MiB ext4 groups. Compare native index reload, exact current
decisions and older-group sets. Then clone the test fixture and
exercise real retirement and group compaction in both arms.
Require exact post-compaction group bytes, signed ranges and
preserved old-group tomb semantics. No format change.
