# MA3962: short projection preimages do not need heap strings

Preserve the SHA-256 domain, length, boundary, key and identity
bytes. Price current growing preimage, fixed-stack preimage with
long-key fallback, and a streaming hash on 8,192-row in-process
full native hint responses, seven paired rotations. Output hint
bytes, independent binary/varint boundary digests, randomized
projection and actual signed replication passed ordinary/race.

| Key field | Stock allocations | Stack arm | Streaming |
|---|---:|---:|---:|
| 48 B | 4,920,736 B / 24,602 calls | 1,250,720 B / 26 | 3,085,728 B / 24,602 |
| 512 B | 7,017,888 B / 16,410 | 6,493,600 B / 8,218 | 7,280,032 B / 24,602 |
| 1,024 B | 11,212,192 B / 16,410 | 10,687,904 B / 8,218 | 11,998,624 B / 24,602 |

The short-field stack arm had median 3.42 → 2.18 ms (wire
269,861 B exact). Longer keys did not get a reliable time gain.
MA3974 qualifies the short stack case only, keeping long-key
behavior and the separate small-tree representation unchanged.
No end-to-end wire or transfer-latency claim from this query.
