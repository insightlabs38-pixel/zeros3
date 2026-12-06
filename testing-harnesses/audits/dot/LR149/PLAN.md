# LR149 frozen page-shape screen

Scope: existing authenticated ZMP1 metadata page format, one file per
page on a 4 KiB-block cloud ext4 mount. Do not alter any reader. Test
native builder code and actual per-file blocks after sync (no inode,
directory journal or NAND claims). Primary: total live union of allocated
page blocks while retaining a complete version history. Secondary:
incremental new page allocations, whole-snapshot reachable files and
encoded bytes, one-/two-block file populations, and rollout coexistence.

Holdouts: actual closed DF44–46 Git tree path/change relationships
(size surrogate only), and variable-width moving synthetic objects.
All outputs retested via native SHA/ordered metadata tree and exact rows.
Baseline duplicate with identical page bytes. Candidate targets:
3 KiB minimum, 7 KiB minimum, 3 KiB plus soft 3,968 B cut, 6 KiB plus
soft 8,064 B cut. A soft cut checks after inserting a row: it does not
promise any hard physical geometry on wide rows.

Advance only if both held-out histories reduce retained page-block total
by at least 5%, with maximum latest reachable page visits <= 110% of
stock, and no generated training family above +3% retained blocks.
If none pass, preserve any Pareto frontier by workload but no default.
A later integration needs live snapshot GC, mixed old/new retained
roots, and inode/journal measurements.
