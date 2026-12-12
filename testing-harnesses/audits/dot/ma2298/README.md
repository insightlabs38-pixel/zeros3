# MA2298: stream large pack indexes through a bounded CRC buffer
Write the exact index in 128-entry blocks and update the same CRC32C incrementally. Existing SHA writer, offsets, footer, sync, close and verification remain unchanged. The unguarded experiment is intentionally a poor fit for small indexes. Six A/B/A rounds each; all 72 complete pack digests and independently verified index entries matched, including 16,384 records in format V1 and V2.

| Lane | Allocated bytes stock/candidate | Candidate process CPU vs stocks |
|---|---:|---:|
| Empty | 536 / 7,320 | 1.252 / .964 |
| 31 records | 2,328 / 7,320 | 1.102 / 1.245 |
| 16,384 records, V1 | 852,504 / 7,320 | .769 / .935 |
| 16,384 records, V2 | 852,504 / 7,320 | .943 / .927 |

This isolates Finish (including fsync); it is not whole-pack allocation or read throughput. The 99% allocation reduction applies only to finalizing these large indexes. Keep small indexes on the incumbent path. A guarded follow-up will test around the crossover and attribute full-stage impact separately. Run bash ma2298/run.sh.
