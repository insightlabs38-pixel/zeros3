# LR96 qualification

- All five native variants completed the fresh native whole and
  4/64 KiB range comparisons (8 cells per shape/width); the independent
  copy-only recheck completed 12 per width on the earlier three shapes.
  Templates retain the exact coded bytes, output, digest, and geometry.
- All 1,152 exact clean/truncation/model comparisons and 50,000
  periodic copy checks passed, both under race in 10.316 s.
- The tested copy-only preview was preserved byte-for-byte. Neither
  protocol nor preferred engine changed; there is no production
  promotion or full-suite claim.
