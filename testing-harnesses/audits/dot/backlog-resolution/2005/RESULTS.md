# Independent native LR48 candidate accepted after extended exact-binary controls

DF215 standalone source e5ed5dc30a7037c21efac7a0b2b6089e0c0bcc7d, SHA256 1d49228c358080e2a282309675dec267173c093c21b0f22d45700388c3d3e8c4. Exact producer identity, normal/race/replay and 18 official libbrotli stream controls passed, including bounded pool clearing and source assertion for untouched dense hot methods. Original short CPU panel 2006 showed large memory savings but noisy low-q5 regressions and was held; longer same two source binaries 2026 resolved that control.

| Shape | Streams across 16 runs | Stock median allocated bytes per run | Candidate median | Median paired CPU ratio | Range across 8 pairs |
| --- | ---: | ---: | ---: | ---: | ---: |
| wide | 1152 | 1365768416 | 1365768416 | 0.802 | 0.538–1.998 |
| warm q9 | 4800 | 110276568 | 110279516 | 0.775 | 0.605–2.094 |
| mixed | 5760 | 6320859072 | 135545192 | 0.506 | 0.347–0.837 |
| low | 5760 | 237542676 | 237543628 | 1.002 | 0.515–1.415 |

All sixteen independent-process exact comparisons passed (17,472 stream operations). Mixed allocation fell 97.86%, and every mixed CPU pair improved. Low-q5 median is effectively parity on the longer control; unchanged wide and warm allocations are effectively identical. Host timing is noisy, so no claim of wide/warm speedup. Control ratios and prior adverse short panel remain preserved. Candidate narrowly selects the first-terminal q8/q9 <=64KiB sparse workspace and retains bounded warm rows; original dense methods unchanged. Accepted independent native patch, not cumulatively integrated.
