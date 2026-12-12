# Paired analysis of the two-CPU scheduling experiment

This compares MA1888 schedules within the same rotated repeat, not
ratios of unpaired medians.

| Layout and factor | Four scheduled-p95 ratios | Improved pairs |
|---|---|---:|
| Raw, separate no-yield vs shared no-yield | 0.073, 0.153, 0.430, 0.212 | 4/4 |
| DEFLATE, separate no-yield vs shared no-yield | 0.325, 0.338, 0.456, 0.138 | 4/4 |
| Raw, add yield to separate process | 3.039, 1.652, 0.218, 1.143 | 1/4 |
| DEFLATE, add yield to separate process | 0.671, 0.299, 0.321, 1.266 | 3/4 |
| Raw, add yield to shared runtime | 0.468, 0.582, 0.400, 0.618 | 4/4 |
| DEFLATE, add yield to shared runtime | 0.667, 0.064, 0.338, 0.319 | 4/4 |

Report ordering and 7,168 signed outcomes matched on the frozen store.
The reader was in-process HTTP (no socket timing); each separation arm
had a warm verifier worker holding its own store handle. This is not a
fresh CLI startup benchmark or a claim about production traffic.
