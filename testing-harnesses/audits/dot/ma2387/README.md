# MA2387: census of retained DF84 pool entries

Instrument the existing eviction, plan take and teardown boundaries only. Count original pool charges for entries that were served again vs entries that were only built/retained once, separately for anchors, decoded sources and encoded plans. Compare low and high concrete pool caps on a generated history and four families drawn from real Zstandard-source data. This is cumulative retired charge, not peak memory; separately record the engine pool peak. Authority bytes must match across budgets, and actual regular/range reads and deep verification must pass. Nothing changes admission here. Pending.

## Result

Authority hashes and exact survivor reads matched across the two budgets for each history. At a 24 MiB pool cap, the generated case retained 18 envelopes and only applied 3; 3.83 MB cumulatively retired without reuse. Four Zstandard-source histories retained 69 and applied 7, but unused envelope charge was only 339 KB. The tighter budget rebuilt 4 / 10 one-use anchor indexes respectively; at 96 MiB every retained index was reused. The high unused-envelope *count* is not alone evidence of memory savings. MA2389 tests whether a small envelope share improves index reuse, with exact re-encode fallback preserved.
