# LR211: a second restart domain for stored DEFLATE blocks

**Complete, prototype only.** LR209 found the predictive unit index did not eliminate much overread for mostly stored (uncompressed) blocks inside a DEFLATE member. Use exact wire and plaintext offsets emitted by the native DEFLATE parser to identify ranges entirely inside a stored payload. Such a range is a direct plaintext slice; misses use the same original predictive reconstruction. This is different from MA413's ZIP STORED method: this study works *inside* a DEFLATE member.

| 48 ranges per shape, native streams | Stored spans | Sidecar B | Direct ranges | Plaintext requested, unit-only → hybrid |
|---|---:|---:|---:|---:|
| Text | 1 | 7 | 0 | 12.05 → 12.05 MB |
| Mixed | 9 | 75 | 25 | 11.13 → 6.20 MB |
| Mostly stored | 32 | 282 | 42 | 31.26 → 5.14 MB |

All 144 output ranges exactly match the original compressed bitstream. These are semantic read counts, not measured SSD/remote I/O and not byte counts for the full archive. No production use. Bind a future index to the exact original stream/recipe and canonical body, retain full proof at publication, and gate any index format change on native signed read and recovery tests. A mixed range touching block headers still uses the existing projection. See LR209 for [the 2026 study on indexing granularity](https://arxiv.org/html/2609.16731v1) and [Rapidgzip's earlier restart work](https://arxiv.org/pdf/2308.08955); unlike those approaches, our oracle is the original compressed output itself.

Reproduce on MA411 with the included Go test: go test -run '^TestLR211StoredBlockRange$' -count=1 -v.
