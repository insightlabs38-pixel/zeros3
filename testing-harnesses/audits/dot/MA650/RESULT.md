# MA650: repeated sorted eviction scan is real on stock DF55

**Native scoped win, clean composition qualifying.** First cache write after reopen, full persistent remote cache, byte pressure sufficient to evict the oldest 10% of entries. At 4,096 stored pages, two baseline pins plus same-binary A/A:
- 411 sorted directory reads / 1,599,612 entry visits became 1 read / 4,097 visits.
- Timed individual write went from 270–294 ms to 2.10–2.13 ms; allocated bytes went from 226.9 MB to 0.76 MB.
- Exact same 411 lexicographically selected evictions, survivors and new checked payload. Logical accounting and native st_blocks totals each match independently; they still differ by 4,088 B for the new page under stock slot accounting. This patch doesn't fix stock's physical budget approximation.
- 1,024-file case: 15.1–16.5 ms to 0.55–0.56 ms; 128-file case: 0.30–0.38 ms to 0.11–0.12 ms. Fifty-four exact, independently rebuilt fixtures across two pins and three arms. Timed region excludes fixture construction, open and survivor recheck.

One sorted snapshot and monotonically consumed cursor per fallback invocation. Tracked-victim selection, target, 10% headroom and cache proof stay unchanged. Unsuccessful removal does not debit cost; keep the accounting conservatively charged. No format or API change. Neither this result nor MA648 times claim whole verification or WAN performance. Still to test: actual DF55 verified-fill lifecycle, race, ordinary producer guard and clean stdlib single-file build. Do not merge into active development.

Unified standalone eviction diff assumes MA648's **pregen** source; the combined diff applies directly to exact stock DF55. Never apply both diffs.
