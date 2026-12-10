# MA1075: paired real F16 checkpoint numeric portfolio

Separate stock DF65/66 and cumulative MA1069 executables; four rounds with two unchanged runs each. Two widths and two real training steps; every whole container, replay and tested range matched. Allocation measurements repeat to displayed precision.

| Training step / width | Encode allocated MB | Decode allocated MB | Stack / stock encode, median paired |
|---|---:|---:|---:|
| 1,000 / 16K | 282.0 → 274.6 | 94.2 → 90.7 | 0.92×, mixed |
| 1,000 / 64K | 275.6 → 268.7 | 88.2 → 85.0 | 0.96×, mixed |
| 100,000 / 16K | 431.1 → 316.8 | 182.0 → 118.1 | 1.05×, mixed |
| 100,000 / 64K | 410.1 → 306.1 | 166.5 → 107.9 | 0.63×, 4/4 |

The late 64K encode was faster in every paired round (ratios 0.52, 0.64, 0.75, 0.62), but the unchanged repeats varied 0.80–1.82×, so do not treat 37% as a stable prediction. Late 64K decode timing was flat, and held-out widths do not justify a general speedup claim. The robust cumulative result is 25–27% less encode allocation and about 35% less decode allocation on the later checkpoint with identical stored bytes. On earlier, mostly nonnumeric-coded windows the gain is ~2–4%. No serving or disk-space gain claimed.
