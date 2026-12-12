# LR569 | Verified local raw spans without changing stored chunks

Test-only: reuse the existing remote raw-grid verifier against local immutable packs. Derive indexes in memory from the native fully verified pack, before exposing them to one sealed observation. Neither the object digest nor existing pack bytes change. This is not a persisted trust scheme: an index recovered from disk would need its own authenticated binding to the immutable pack identity. An absent or invalid index must use the existing whole-record path.

Across two pinned ZIP releases all 324 signed 4, 64 and 512 KiB ranges were byte-exact. For 18 signed 4 KiB requests per cell:

| Release | Raw local file bytes | 4 KiB proof grid | 16 KiB proof grid |
|---|---:|---:|---:|
| rev0 | 1,804,692 | 143,265 | 281,299 |
| rev2 | 1,431,897 | 147,456 | 325,103 |

The 16 KiB serialized index was 4.8–5.0 KB, versus 15.3–15.4 KB for 4 KiB. Building either with the current verification pass read 3.56–3.57 MB. In file-returned bytes alone, the one-time cost would break even after roughly 39–51 repeated narrow requests for 4 KiB, or 43–59 for 16 KiB on this same query mix and immutable pack set. Does not include CPU, memory, actual disk I/O or persistence. The widest lane saved only 6–8% of bytes and doubled calls. Do not use a universal raw-index policy.

[Bao's BLAKE3 verified streams](https://github.com/oconnor663/bao/blob/master/docs/spec.md) put proof material alongside a native tree digest; ZeroS3's durable content identities are SHA-256 and are unchanged here. This experiment follows the repository's already implemented full-pack-to-block verification instead of proposing a new hash. Use the test-only patch with LR568's verified ZIP inputs (from LR548), MA1653/MA1724 fixture tooling, and the pinned DF77/78 source. Keep it out of production until the trust and lifecycle contracts are explicit.
