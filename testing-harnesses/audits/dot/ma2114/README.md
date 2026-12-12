# MA2114: large-byte journal-hash control

Use a 48 MiB + 37,921 B ext4 file derived from an official zstd archive,
with production-sized 16 MiB blocks. This stresses the real hash
pipeline, not a serialized journal workload. Independent SHA-256 of
each block is the oracle. Every arm agrees and issues the same ReadAt
counts and total logical bytes. Seven alternating pairs, three hashes
per arm; both programs read the same file.

| Unverified bytes | Stock allocation per check | Candidate | CPU ratio |
|---|---:|---:|---:|
| 50,369,569 | 2.099 MB | 2.099 MB | 1.012 |
| 16,815,137 | 2.098 MB | 2.098 MB | 1.085 |
| 37,921 | 1,049,387 B | 41,755 B | 0.096 |

The isolated short tail repeated its benefit in all seven pairs.
The full cold case has no meaningful allocation effect and mixed
timing. One remaining full block plus a tail was slower in six of
seven pairs despite identical buffer sizes and read calls. Do not
dismiss that as noise or infer a universal speedup. MA2116 reruns the
boundary on nginx bytes, longer timed windows, and separates queue
sizing from scratch sizing. These are logical file reads, not SSD
traffic or whole service measurements.
