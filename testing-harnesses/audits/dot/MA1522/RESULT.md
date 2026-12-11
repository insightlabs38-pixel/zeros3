# MA1521–MA1522: a byte-exact full-block entropy table

**Disposition: hold the engine edit.** In Go 1.27/linux-amd64 with the
DF71/72 integration source (`7f46a23d99a45afe261c205eeb7067023cfeaf32`,
blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`), a 4 KiB lookup table
avoids most full-block calls to Log2 without changing any term or the
summation order. The arithmetic is exact, but chosen-codec CPU did not
win reliably enough to justify default code and retained table bytes.

- MA1521 checked all 511 cached nonzero terms, 256 generated distributions
  (38 near the gate), and 15 release controls for exact entropy bits.
- MA1522 separately compiled stock and candidate engine/test binaries.
  All 66 rotations per build matched exactly in gate decision, codec,
  stored length, and stored-output SHA-256. Partial blocks still use
  the original math; high counts are also computed as before.
- Median paired candidate/stock wall ratios from three alternating
  pairs, with all three samples reported per cell below:

| Fixture | Size | Gate ratios | Selected encode ratios |
|---|---:|---|---|
| Source | 65,536 B | .928/.933/.904 | .954/1.199/1.140 |
| Git release archive | 65,536 B | .811/.695/.909 | .875/.891/2.690 |
| FFmpeg release archive | 65,536 B | .975/.596/.906 | .943/.859/.862 |
| Source control | 65,423 B | .814/1.035/1.232 | .428/1.203/1.074 |
| Git archive control | 65,423 B | 1.033/.885/1.078 | 1.109/.639/.878 |
| FFmpeg archive control | 65,423 B | 1.007/.871/.923 | .844/1.005/1.046 |

The strong gate-only result is consistent in the full-block lanes. It
is not an ingest speed claim: the controls vary widely, and source
encode is slower in two pairs. Stock gate remains as-is. A future
whole-pass profile should attribute appreciable projected CPU to the
gate before a longer run; do not keep repeating gate microbenchmarks.

Reproduce by placing the scripts and test files in the corresponding
audit workspace directories, with `recovery-df7172/src` at the pinned
source, the same native run helper/toolchain, and the MA1510 Git and
FFmpeg archives in `ma1510/corpus`. `generate.py` is experimental only.
