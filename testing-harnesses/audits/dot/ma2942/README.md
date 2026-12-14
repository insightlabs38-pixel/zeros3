# MA2942 · Physical ext4 headroom of original legacy regroup

Run exact qualified MA2931, unchanged. Measure each inode's
allocated blocks in the authority subtree: before regroup,
after group fsync immediately before the first legacy unlink,
and after reopening. This excludes device traffic and
filesystem-global journal/inode overhead.

| Real legacy inputs | Initial | At first unlink | After reopen | Temporary extra |
|---|---:|---:|---:|---:|
| 12,288 compact body files | 49.70 MiB | 51.21 MiB | 3.21 MiB | 1.51 MiB |
| 2,048 many-piece body files | 9.01 MiB | 15.64 MiB | 7.64 MiB | 6.64 MiB |

The initial legacy allocations were identical at the first
unlink; all replacement authority groups already occupied blocks.
Final allocation fell in both cases, but the many-piece case
temporarily needed almost as much additional allocated space as
its final state. This is not a disk-free-space admission threshold.

All ordinary live/multi-piece authority records and every piece
identity matched after reopen. A real shadowed legacy record
stayed retired. All 96 signed reads matched, including ranges
crossing the old multi-piece boundary. MA2945 now tests retiring
equivalent legacy batches only after native write/sync/index
publication. Reproduce: `bash ma2942/run.sh`.
