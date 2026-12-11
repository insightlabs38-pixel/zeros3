# MA1179: guard the all-pack tier move catalog index

**Qualified independent patch on DF69/70.** For `-all` only, with at least
256 requested IDs and 1,024 catalog entries, collect requested source/
target descriptors in one scan. Other requests keep the original lookup.
Sorting, duplicate handling, direct target stat, report/error ordering
and migration implementation are unchanged.

An actual 1,050-pack test matched the guarded full report with the
unchanged explicit linear control, including duplicate explicit IDs.
Six signed reads, deep Verify, stock move/read and adopt-target
lifecycle, and producer identity passed in both ordinary and race
runs. Exact reproducible zero-fuzz application; no producer-key change.
The computer briefly paused during the unfinished race compile; resumed
only that lane from verified source and retained ordinary/stamp receipts.

[MA1176](../MA1176/RESULT.md) measures the plan improvements separately.
Do not infer migration throughput or use this guard for sparse requests.
