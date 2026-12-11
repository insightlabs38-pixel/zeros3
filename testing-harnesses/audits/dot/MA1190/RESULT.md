# MA1190: verified staging can reuse much more than the copy buffer

Native 32/256 raw and 16 compressed-pack moves; four paired rotations
across three arms, all with MA1181's copy reuse. Exact source pack IDs,
moved bytes, no-op retries, 108 signed reads, and all deep checks matched.
Verification, checksum tests, writing and fsync order are unchanged.

| Native batch | Copy reuse only | Also reuse payload/decode | Also reuse buffered reader |
|---|---:|---:|---:|
| 16 compressed packs | 16.43 MB | 8.39 MB | 7.98 MB |
| 32 raw packs | 46.05 MB | 37.88 MB | 14.00 MB |
| 256 raw packs | 173.00 MB | 105.86 MB | 78.86 MB |

These are allocated byte totals, not peak memory. CPU remains noisy:
on 256 packs the reader-reuse median was 1.168× and crossed parity
(0.212–2.211×). Payload-only had a different, also mixed range.
Preserve the experiments, not a production speed claim. Next isolate
the verifier under a controlled warmed-file replay, and qualify no
reader change unless that cost is otherwise acceptable.
