# LR826 · Separate legacy migration headroom from final file savings

[Scylla's incremental compaction](https://github.com/scylladb/scylladb/blob/master/docs/architecture/compaction/compaction-strategies.rst#incremental-compaction-strategy-ics)
releases input fragments as replacements become available.
[ScaleLFS, FAST '25](https://www.usenix.org/system/files/fast25-ha.pdf)
studies reclaim when a log runs short of free segments.
[DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf)
can discard dead extents without carrying live data; that does not
apply to a legacy body that still needs its new, verified location.
Test only retiring old files after their corresponding durable batch.

Replay the stock DF91 group cut rule, frame/header and seal sizes
for four synthetic legacy-record sizes. Charge 4 KiB per allocated
page, not disk traffic, and compare the same output layout with
0, 1, 2 or all batches of deferred release. Never remove an input
before its corresponding replacement is durable. This does not
model journal, inode usage, open-file references, or delayed device
reclaim. The baseline native ext4 measurement is MA2942.

| 12,288 files | All old files retained through sync | One-batch release lag |
|---|---:|---:|
| Short body records | 2.10 MiB additional | 1.00 MiB |
| Mixed sub-page | 25.66 MiB | 1.00 MiB |
| Near-page | 47.53 MiB | 1.00 MiB |
| Clustered, mixed record sizes | 336.91 MiB | 1.07 MiB |

If native headroom follows the model, keep the existing group cuts
and verify the post-sync, indexed-before-unlink boundary. A candidate
must account for actual available blocks and directory syncs, show
first and later ordinary write failures leave readable old/new data,
and recover from a fresh process without output/layout drift.
Do not infer no ENOSPC risk from rounded file bytes.
Reproduce with `node lr826/headroom-model.js`.

Even with unchanged group writes, syncing 256 possible shard
directories after every batch has a separate cost. For independent
uniform shard names, the expected distinct directories in a batch
of size (m) are (256(1-(255/256)^m)). Equal-size batches in the
12,288-file medium and near-page lanes imply roughly 8,000–9,600
directory syncs versus at most 256 when synced once at the end.
This is an occupancy estimate; MA2945 counts the actual calls and
measures timing without block-accounting hooks.
