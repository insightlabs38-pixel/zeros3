# MA1209: failed sparse-file probes reuse one donated frame

**Advance a scoped reusable-read-buffer patch.** Seven alternating
pairs per lane, 512 exact reads per paired arm, with existing sparse
files, 12.5% hits, all hits including a short final record, and a
missing filename. Hit/miss counts and retained successful data were
identical; no lookup was skipped.

| Lane | Stock → reuse allocated bytes | Paired CPU ratio |
|---|---:|---:|
| Existing file with only holes in read span | 9.44 MB → 19.4 KB | 0.142× |
| 12.5% hits | 9.44 MB → 1.20 MB | 0.357× |
| Dense hits | 9.42 MB → 9.42 MB | 0.997× |
| Missing file | 172 KB → 172 KB | 0.953× |

Hole and sparse lane CPU improved in every pair; dense and missing
controls crossed parity. This is an isolated cache file read path,
not a device/remote latency claim. MA1204 showed matching signed
origin traffic and less cumulative allocation in the sparse
prefix-seeded workload, with noisy CPU.
