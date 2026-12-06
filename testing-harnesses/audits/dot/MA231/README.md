# MA231: Move unchanged snapshot pages into slabs one batch at a time

**PROMISING offline prototype.** The LR150 reader can keep the
exact root while old loose pages are incrementally replaced.
Seal and sync one slab, verify it against source digests, stage
and atomically publish the checksummed locator, sync that directory,
then retire just those loose copies. Reopen and verify the immutable
native tree at each step. No normal engine mode changed.

| Retained stock page history | Loose before | Peak during cutover | Packed after |
|---|---:|---:|---:|
| Git trees | 884,736 B | 1,150,976 B | 577,536 B |
| Moving-width | 6,496,256 B | 6,762,496 B | 4,632,576 B |
| Stable | 897,024 B | 1,159,168 B | 577,536 B |

Peak includes the simultaneously staged and current directories
as well as both copies of the active slab. The wide case starts
with 718 unique pages; extra data blocks are 266,240 B instead of
holding a second multi-megabyte copy. This is a measured bound for
these fixtures, not proof that the full directory stays small.

138 full native verification checkpoints across 27 staged groups.
Six actual child process exits (through post-unlink) verified exact
contents after reopening. A deliberately unpinned old registry view
fails after retire; the lock test proves an exclusive writer cannot
bypass a shared reader. A committed missing slab fails even if the
same loose page exists. No filesystem power-loss test. Old engine
integration would need a format fence before any unlink.

The current-directory rewrite is measurable debt: 344,604 B of
registry writes for only 718 pages. Next compare a bounded committed
append log and checkpoint replay. No deployment or production
migration claim. See [REPRODUCE.md](REPRODUCE.md).

Both cutover panels and the subprocess interruption matrix also
passed under Go's race detector (36.575 seconds).
