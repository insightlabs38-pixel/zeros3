# MA2955 · Bounded two-pass regroup trades live heap for a reread

On MA2951, validate every old body before the first append.
Retain the full identity of each validated serialized file, not
its full payload. The second pass rereads it and compares exact
hash/length before append. Keep original group cuts, same group
syncs, and publish-before-unlink. This changes no disk format.

| 97-piece ext4 bodies | Sampled post-GC heap delta, stock → bounded | Paired wall |
|---|---:|---:|
| 512 | 1.83 MB → 0.05 MB | 1.34× |
| 2,048 | 7.50 MB → 0.45 MB | 1.14× |
| 4,096 | 14.94 MB → 0.83 MB | 1.10× |

The largest lane cut sampled live heap by 94% at durable
boundaries, **not** peak RSS. Elapsed timing excludes forced-GC
sampling. CPU rose 26% at 4,096; total allocation rose about
2%, and the stock one-pass path wins on small cases. Keep as
a possible memory-constrained option, not a default.

Reports, group files, file blocks and sync counts matched in the
paired runs; 144 signed native reads and 96 more after two abrupt
process exits were exact. Process exit is not power loss. MA2956
tests direct ownership into the group buffer to remove one copy.
Replay: `bash ma2955/run.sh`, then `cd ma2955; python3 compare.py`.
