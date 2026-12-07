# MA321: Hash borrowed CDC views during local sync scanning

**Selected on the audit overlay.** The local scan only saves chunk digests,
lengths and file offsets. Hash the borrowed CDC view before advancing, instead
of allocating a full copied chunk, and release the pooled chunker on exit.
No data bytes escape the scan; file mutation checks and upload rereads stay
unchanged.

| Ext4 fixture | Stock → candidate allocated bytes | CPU candidate / stock | A/A |
|---|---:|---:|---:|
| Empty | 524,645 → 8,893 | .061 | 1.011 |
| 19 bytes | 524,829 → 9,053 | .082 | .980 |
| 32 MiB random | 35,844,272 → 625,720 | .829 | 1.008 |
| 32 MiB periodic | 34,104,880 → 550,584 | .966 | 1.081 |
| 32 MiB executable bytes | 35,485,104 → 610,736 | .835 | .982 |
| 32 MiB Go runtime source bytes | 35,616,432 → 579,248 | .912 | 1.033 |

Seven matched rotations. Toolchain-source and executable fixtures are
assembled from a fixed prefix sequence, not independent software releases.
CPU denotes the local scan, not a signed upload speed or overall RSS.
Empty and tiny cases show pool reuse in this measured steady-state loop.

Every digest, size, offset and failure response matches stock. Real signed
sync, ordinary-PUT CDC equivalence, no-op resync, restart/resume, and a local
file mutation abort passed normal and race checks.
