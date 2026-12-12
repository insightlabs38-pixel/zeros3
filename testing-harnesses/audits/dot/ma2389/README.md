# MA2389: price an independent envelope-cache ceiling

Hold the DF84 solver and exact fallback encode constant; allow existing retained windowed envelopes to consume either the original amount (A/A) or up to 1/16 or 1/32 of the working-set budget. MA2387 found many unconsumed envelopes but very different charges by family. Measure whether leaving space for anchor indexes reduces net CPU under 24 / 96 MiB pool caps, or merely shifts work into apply. Use fresh-process exact authority hashes, full readback, verification, actual index builds and plan hits. No storage format or new solver rule.

## Result: keep the existing policy

Forty-eight fresh subprocesses passed (three interleaved repetitions, two families, two budgets, stock A/A, 1/16, and 1/32). Within each family the authority hash, all three applied plans, surviving bytes and deep verification matched.

At 24 MiB on the generated history, 1/16 cut the peak *charged pool* from 25.17 to 22.58 MB, without changing six index builds or three plan hits. It did not reduce measured process RSS (142.8 vs 144.6 MB median) or show a CPU win. 1/32 lowered charged pool to 21.79 MB but lost a plan hit, added an index build, and allocated 13% more while raising sampled peak RSS to 154.5 MB. At 96 MiB the only charge change was a 1.21 MB reduction from 1/32 on the generated history. Neither quota changed index builds, plan hits or charges on the authentic zstd-source control; its envelopes already fit.

Housing fewer encoded plans does not necessarily make room for an index large enough to admit. Peak charged bytes describe the pool's retained/borrowed entries; they are not peak process RSS. Preserve the stock ranking/default. A future experiment should reduce the resident index itself or avoid copying transient encoder output, rather than tax all plans. Run `python3 ma2389/analyze.py` to verify all 48 rows and reproduce medians; mode 0/2 are A/A, 1 is 1/16, 3 is 1/32.
