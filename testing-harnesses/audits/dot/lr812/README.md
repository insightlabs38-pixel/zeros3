# LR812: seal byte economy

[RASK (FAST ’26)](https://www.usenix.org/system/files/fast26-zhao.pdf)
coalesces adjacent logical addresses, with range-aware split and
merge to avoid fragmenting their index. Here the frames are adjacent
but their public identities are independent 32-byte content digests.
Contiguity can remove offsets, not the exact 32-byte key. Preserve
frame starts, sizes, kinds, digests, and legacy explicit encoding
for any non-contiguous seal.

The measurement opened all 23 original group files from the MA2755
history and libarchive and MA2761 short-pin seeds. All 20 seals
were contiguous. It
independently checked CRC32C for the seals and their referenced frames,
verified each key against the frame, and reconstructed every compact
entry exactly. Include a byte for the candidate marker.

| Source | Group-file bytes | Omit offsets | Also pack kind | Deflate-6, only if smaller |
|---|---:|---:|---:|---:|
| History | 73,270 | 510 | 715 (0.98%) | 0 |
| Libarchive | 49,960 | 324 | 483 (0.97%) | 0 |
| Short pins | 195,128 | 2,776 | 2,776 (1.42%) | 427 |

The unmodified files' physical allocation was 94,208 / 65,536 / 212,992 bytes,
equal to the 4 KiB rounded model. No compact arm crossed an
allocation boundary on any fixture. Projection only,
not a writer or a physical rewrite. A version gate and recovery
compatibility would be needed to change the wire format; no change
is warranted at this measured scale. Digests remain complete.
