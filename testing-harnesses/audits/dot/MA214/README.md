# MA214: Reuse the LIST seek iterator; keep the skip budget

**EFFECTIVE: select the exact earlier MA10 seek scratch patch.** Folded
directory pages now reuse the existing table iterator and key scratch,
not previously decoded result rows. No new cache, format, ordering,
delimiter threshold, metadata read or signing behavior. Known short
groups usually do not seek, so they see no heap change.

| Actual edited overlay, 16 concurrent callers | Stock → reused heap/page | Full wave time |
|---|---:|---:|
| Deep groups | 6,619 → 3,028 B | 3.38 → 3.18 ms |
| Medium groups | 6,614 → 3,037 B | 4.11 → 3.34 ms |
| Mixed groups | 4,239 → 2,493 B | 2.85 → 2.40 ms |

107,100 exact page checks across native geometry, restart, parsed-page
and concurrent-read panels. Tail varied: deep sample p95 240 → 272 µs
even as wave time fell, so no generic latency or tail benefit. Two
clean/read-only fixture views (published V4 with or without eager overlay)
and two/four-worker panels retained exact cursors and payload receipts.

Keeping a parsed page on a same-page seek and jumping based on page or
restart evidence were compared separately. The restart arm can win on deep
batches, but some folded cells took ~1.49× baseline and the page-only
rule had many small regressions. Preserve the independent exact restart
preview on top of the selected iterator change. No threshold adoption.

Exact selected source is the same SHA as the LR140 candidate that
passed pinned delimiter/pagination/Unicode/XML, namespace concurrency,
producer identity race (27.423 s), standalone compile and vet. Exact
restart-only follow-on diff from that source also passed pinned wire,
large-overlay listing and DF45 race (26.136 s). Neither proof result
turns the unselected threshold strategy into a general speed gain.
