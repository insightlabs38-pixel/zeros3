# MA147: block-local upper-tail DEFLATE proof

**EFFECTIVE. Select the shared-reader arm.** Packed proofs of DEFLATE-blocked records larger than 128 KiB no longer allocate a complete decoded body. Decode each compressed block into worker scratch for that block, check its original block hash, and fold the ordered logical bytes into the required full SHA-256. Raw blocks are consumed as read-only slices after their own digest check. The final code preserves the original file open, header read, remote invalidation/reread and error/copy selection paths. Routine returning reads, 128 KiB-or-smaller proofs and LZRC helpers retain their existing behavior.

| Native 96-record proof check | MA146 allocated | Shared arm allocated | Paired wall |
|---|---:|---:|---:|
| 256 KiB / 64 KiB blocks, compressible | 25.62 MB | 0.22 MB | 0.600× |
| 256 KiB / 64 KiB blocks, mixed raw/compressed | 39.15 MB | 13.65 MB | 0.594× |
| 256 KiB / 16 KiB blocks, compressible | 25.65 MB | 0.17 MB | 0.749× |
| 256 KiB / 128 KiB blocks, compressible | 25.47 MB | 0.34 MB | 0.666× |

36 matched pairs per lane, six rotating cohorts; affected code is chunk proof, not full Verify or foreground throughput. Mixed payloads still spend about 13.6 MB on stored input above the existing cap. Codec-2 scratch stays at one block, 128 KiB maximum; the loopback fixture used 64 KiB per worker for 24 chunks across three offloaded packs. Same-binary small-record and qualification details are separate. No storage layout or data format change.

Independent 192-microbench cohort and attribution options are preserved: reserved-full improves some timings but retains a 256 KiB buffer, unlike streaming. The first direct fast path was not selected; it could repeat opening/reading on a problem record. Shared-reader candidate passed exact data/dictionary/error parity and verified duplicate recovery, while preserving one original retry path. See QUALIFICATION and REPRODUCE.

Next: LR89 shifts to storage density, testing an offline static reversible recipe search against equal-seek generic compression and frozen independent corpus families. Do not execute embedded decoder code.
