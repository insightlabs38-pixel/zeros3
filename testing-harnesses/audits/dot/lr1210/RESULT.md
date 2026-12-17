# LR1210: cut scanning depends on request shape

The Go harness extracted the exact pinned cut function and matched all 28,812 shapes against one-sum-per-submission, including an oversized first submission, a signal-free first leader, empty records, and exact group boundaries. All arms allocated zero. Across five measurements the wide accepted queue moved from 1,553 / 1,500 ns in the two stock controls to 915 ns. Early cut was effectively unchanged (49 / 46 vs 50 ns), while singleton moved from 5.6 / 5.9 to 6.7 ns, and zero-record groups from 151 / 153 to 174 ns.

Hold the broad one-pass rewrite. This is isolated scalar work performed while the queue lock is held, not end-to-end latency. LR1212 checks a narrower alternative that retains the original no-lookahead path. Real signed J2 phase gates remain necessary.
