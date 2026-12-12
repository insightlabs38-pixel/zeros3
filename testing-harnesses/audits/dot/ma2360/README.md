# MA2360: avoid loading nonexistent next children on the final decoded bit

MA2353 sampled plain literals at 14–25% of bounded-client process CPU on the zstd fixture. Separate the terminal step of the plain literal loop, and separately test the same terminal shortcut for matched literals. Both keep the existing bit selection, probability update and normalization. No architecture instruction or code format changes.

Compare two initial stock arms and two candidate arms in rotated order; whole native LZRC block decode, exact output and final model across real nginx/zstd slices and repeat control. If no win above the stock split, reject without a separate signed compile. Pending native results.

The direct native run completed over all 72 exact model/output blocks. Plain-only was about 2% slower on nginx and inside A/A on zstd; the combined variant was ~1% faster on nginx but 2.6–3.4% slower on zstd. This is not enough to justify signed qualification. No patch selected. Source artifact `f774464ea392421a524c98144ed334acf4a65cb7`; analyze using `ma2360/analyze.py`.
