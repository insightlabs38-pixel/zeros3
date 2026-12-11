# MA1519: split the native entropy histogram only as an experiment

Compare the scalar histogram with two or four independent counters per symbol and an exact integer lane reduction. Final symbol counts, accumulation order, math.Log2 terms and gate decisions did not change across 210 native control comparisons. Keep the current scalar default: 32 KiB-plus benefits were content-dependent, and four lanes lost on a 4 KiB source block (2.97→4.48 µs). For 64 KiB, source was effectively tied, archive improved ~26.4→23.9 µs, periodic input was tied. No uniform threshold or end-to-end gain.

Reproduce on DF71/72 with the supplied test and the MA1510 FFmpeg archive. The exact gate test is a CPU-only measurement; no codec choice was changed.
