# LR547 | Actual repack control for the source-history discard bound

Use identical copies of each LR546 source-history store, with no physical pack mutations outside the normal stock repacker. Compare the CLI default (compression auto, default live threshold and target), a single raw source rewrite, and an unbounded raw rewrite. Independently signed whole reads matched all 24 live objects, post-reopen reachability passed and every final pack verified.

| Retention | Alternative | Actual pack-file writes | Actual allocated pack bytes reclaimed |
|---|---|---:|---:|
| Current only | Stock auto | 1,909,826 | 6,651,904 |
| Current only | One raw source | 3,537,540 | 1,298,432 |
| Current only | All raw sources | 5,514,712 | 2,023,424 |
| Keep one prior | Stock auto | 2,189,680 | 6,373,376 |
| Keep one prior | One raw source | 3,853,260 | 983,040 |
| Keep one prior | All raw sources | 5,302,006 | 1,245,184 |

This raw source corpus does have 1.20–1.95 MB of aligned dead regions (LR546). But stock already recovers 6.37–6.65 MB for 1.91–2.19 MB of replacement writes because it also compresses live bytes. The raw-only pack control recovers almost exactly the aligned dead estimate but rewrites most survivors. Discard geometry could matter against the latter, not as a general replacement for stock repack. Test already-compressed histories before considering the write-avoidance case; no new format from these results.
