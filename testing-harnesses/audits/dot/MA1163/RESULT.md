# MA1163: sharing the legacy JSON scanner kept the measured allocation effect

Four native persisted-legacy-JSON fixtures cross 600/1,800 operations and short/long keys, six paired reopens each. Exact namespace and retained-history dumps, no checkpoint-loading confound, existing JSON equivalence. The only duplicate scanner is the stock diagnostic control; the tested alternative handles ordinary and projected paths with one shared scanner.

- Short-key allocated bytes stayed at **0.9961× / 0.9952×** (600/1,800); long-key **0.9583× / 0.9477×**. These repeat the MA1160 coarse-guard effect without keeping a separate production scanner.
- Time ranges cross parity all four shapes; report memory only. No compact binary, journal format, or compatibility-floor change. MA1164 qualifies the shared scanner without the diagnostic duplicate or toggle; keep the tested artifact separate from MA1162.
