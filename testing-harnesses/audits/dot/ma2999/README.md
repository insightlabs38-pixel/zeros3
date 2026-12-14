# MA2999 · Reuse snapshot root tables and page-verification scratch

The two changes were timed separately on the same catalog:
cold derives the caller's root table once rather than rebuilding
it for the memo; warm keeps a lazy buffer within this scan only
and still re-hashes each distinct page. The root memo guard
and byte ceiling are unchanged. See raw/result.json for paired
ratios and placebo from six matched triples.

| Lane | Alloc candidate / stock | CPU candidate / stock |
| --- | ---: | ---: |
| Legacy cold, one root table | 0.923 | 0.905 |
| Paged shared cold, one root table | 0.963 | 0.883 |
| Paged edited cold, one root table | 0.969 | 0.916 |
| Paged shared warm, one buffer | 0.798 | 0.581 |
| Paged edited warm, one buffer | 0.804 | 0.830 |

Warm allocation improved all twelve pairs, by about 0.8 MB
per scan. The edited fixture had 139 distinct pages among 288
references; shared had 23/276. Cold paged allocations varied
substantially in A/A and do not establish a broad gain. Cold
legacy saved ~1.18 MB in six of six pairs. All 90 table scans
and 12 independently checked signed queries were exact; damaged
pages were rejected even with warmed memos and restored pages
worked again. Integrated memo and stats oracles also passed.
