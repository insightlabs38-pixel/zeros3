# MA4132: independent Go exponent split repeats a genuine tradeoff

Exact standalone frame archives on ext4, independently reopened from
their own header and extent table. Three authentic last checkpoints,
three pinned row-preserving tensor slices each. Compare raw/byte-plane
Go DEFLATE with the DF110-style entropy retry and saving floor against
split-exponent DEFLATE and exponent-only Huffman, keeping the other
float bits and frame digests. The split arm falls back to the incumbent
when combined payload isn't smaller. Equal validated widths and exact
input SHA. All 2,025 requests per phase matched bytes and frame digest,
and every one of the 27 physical/result rows was equal ordinary/race.

| Family | 16 KiB split-Huffman ext4 vs same-width incumbent | vs 256 KiB incumbent | 4 KiB file-source vs 256 KiB incumbent |
|---|---:|---:|---:|
| OLMo F32 | -10.1% | -2.4% | -92.6% |
| Pythia F32 | -12.1% | +3.3% | -92.2% |
| Smol BF16 | -14.8% | -5.8% | -92.9% |

At 256 KiB, split-Huffman alone saves 2.4%, 4.9% and 6.5% allocated
for the three families. The 16 KiB directory is 4,616 B instead of
296 B per archive; it is charged to storage and loaded separately from
each range's reported record reads. Wide 512 KiB traffic also falls
29–35% against the 256 KiB incumbent; this is because the prototype
verifies only intersecting frames, not a signed product claim.

This test distinguishes native file extents and actual file read
return bytes, not disk-device I/O, cache behavior, CPU or ZeroS3's
representation format. [MA4154](../ma4154/PLAN.md) tests whether one
adaptive codec layout improves on the fixed frontier under genuinely
separate training and held-out ranges. Do not adopt a width or codec
by default here.
