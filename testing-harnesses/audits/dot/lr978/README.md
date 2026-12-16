# LR978: split exponent coding, not archived table dependence

Follow up [LR976](../lr976/README.md) on exactly the same immutable
samples. Preserve each word's sign and fraction, DEFLATE the remaining
bits, and price the actual exponent lane, byte padding, lengths and
one fixed frame header. Independent Huffman supports frame-raw fallback.
Compare against the smallest of raw bytes, raw-word DEFLATE and byte-plane
DEFLATE at the same width. This is a frame codec screen, **not** the
ZeroS3 storage engine or a replication of NeuralZip. The incumbent uses
Python zlib level 6, not the engine's record or recipe compressor.
1,134 frames reconstructed entire words exactly in split DEFLATE and
81 sampled exponent fragments also round-tripped canonical Huffman.
The byte quote for Huffman frames uses exact code lengths; no latency
claim. Equal common headers are charged to each arm. For reused role
tables, charge a 32-byte ID and book bytes once per test object, not
per frame. No costs assumed for actual on-demand book retrieval.

Independent split vs equal-width incumbent, all later samples:

| Family | 16 KiB | 64 KiB | 256 KiB |
|---|---:|---:|---:|
| OLMo F32 | -7.08% | -2.21% | -1.47% |
| Pythia F32 | -8.10% | -7.54% | -5.15% |
| Smol BF16 | -13.12% | -6.13% | -5.76% |

Changing width still changes the comparison. Against the **256 KiB
incumbent**, the independent 16 KiB arm is 2.13% smaller for OLMo,
3.19% larger for Pythia and 5.32% smaller for Smol. Pythia 64 KiB is
0.17% larger than its 256 KiB incumbent. The same-width gain alone does
not justify a universal 16 KiB format.

Never train a refresh on the target: use the previous checkpoint only.
At 16 KiB Pythia reused beats independent by about 5.5 KiB on 2.30 MB;
refresh is no better than frozen. For OLMo and Smol, rolling refresh
improves frozen but still loses to independent. Across all sizes,
book reuse generally does not recover enough bytes to justify a pinned
table and future fetch. Keep the independent arm for native verification
against actual engine compressor, physical records, and retained bytes.
Do not promote a new format or cross-version dependency from this screen.

Reproduce: `python3 lr978/screen.py >lr978/observations.json`.
