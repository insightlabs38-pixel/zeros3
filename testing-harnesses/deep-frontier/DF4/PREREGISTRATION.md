# DF4 preregistration

Baseline `95917748a9d39fdeccea1e0204f4173b68174151`. DF3's real mixed portfolios and exact frame footprints replace GF4's uniform region economics. A two-transition curl policy wrote 51,519,488 B more than deferring with essentially the same final allocation. DF2-SATURATION showed distinct regimes for simultaneous requests sharing a revision and for genuinely distinct replay work. Treat short bursts, sustained shifts, and delayed maintenance as separate hypotheses.

1. Compare the ordinary signed service, fixed DF3 placements, LRU/CLOCK or equally strong simple admission, and the existing experimental overlap driver's same-revision and distinct-revision controls. Test whether avoiding repeat work with a price-aware transient cache or bounded active sharing helps foreground tails when hot keys rotate. A cache can have a benefit where persistent migration has a loss.
2. Measure the cost of alternate DF3 choices using its native planner and actual staged writes, with persistence priced against expected duration and benefit rather than a request-rate threshold alone. Compare no change, immediate migration, lease or hysteresis, and an amortized or rent-aware rule. Use bounded hindsight enumeration for sampled decisions and record the difference between measurable risk and prediction error. Keep speculative migration off the live write path until exactness and resource guarantees hold.
3. Replay deterministic signed native traces spanning stable popularity, return after eviction, abrupt shifts, unrelated distinct-key bursts, updates and background maintenance. Compare cold and warm reads, whole and range requests, and concurrent HEAD and PUT at appropriate loads including 1, 2, 8 and 32 clients. Record sample counts, per-class p99, timeout/failure denominators, CPU, transient memory, admission/queue delay, reuse, staging/carry writes and maintenance completion. Keep calibrated estimates separate from actual signed timings.
4. Require exact verified output and revision-scoped ownership, bounded concurrency/memory, cancellation and publication-safe fallback. Default behavior and main are protected. Freeze winner and traces before fresh validation and use independent reruns. A negative result must distinguish bad prediction, unavoidable replay, contention and policy overhead.

Use known curl, nginx, jq or cmark and existing GF4 traces only for development. Native confirmation fixture bytes below were downloaded and hashed without decoding or timing. Freeze at least two workload shifts before opening the confirmation families. Sources are upstream codeload archives for release tags, available from the GitHub repositories named below.

| Upstream and tag | SHA-256 of exact compressed data |
| --- | --- |
| libuv/libuv v1.48.0 | 8c253adb0f800926a6cbd1c6576abae0bc8eb86a4f891049b72f9e5b7dc58f33 |
| libuv/libuv v1.49.2 | 388ffcf3370d4cf7c4b3a3205504eea06c4be5f9e80d2ab32d19f8235accc1cf |
| ninja-build/ninja v1.11.1 | 31747ae633213f1eda3842686f83c2aa1412e0f5691d1c14dbbcc67fe7400cea |
| ninja-build/ninja v1.12.1 | 821bdff48a3f683bc4bb3b6f0b5fe7b2d647cf65d52aeb63328c91a6c6df285a |

## Confirmation coverage amendment

Add the nearest earlier and later registered releases to both holdout families
so each store contains four distinct authentic versions. Their exact pinned
archives and independent fetch procedure are in `confirmation-fixtures.tsv`
and `fetch-confirmation.sh`. The additions were downloaded and hashed only.

Register two independent shift shapes before any timing on these families.
Crossfade migrates demand progressively from version 1 to version 2 while
native maintenance works. Alternating revisits versions in the sequence
1, 3, 1, 2, 2, 3, 0, 1 in equal-width epochs. The supporting paced and
signed revision traces supply queue and correctness controls. Use a 2 MiB
cache cap on libuv and 384 KiB on Ninja, with the same cap for each lane
within the family. Freeze the candidate and comparators separately after
the development range and migration evidence, then run independent copies
with reversed lane ordering. Keep any homogeneous palette selected by the
optimizer in the results and report candidate applicability directly.
