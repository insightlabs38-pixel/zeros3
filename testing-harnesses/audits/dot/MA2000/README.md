# MA2000: first-touch range replay with wholesale serving-cache purges

Retested the MA1996 alternatives using a full purge of serving
caches for every isolated request, as well as invalidation of
the remote page cache. Retained the mixed trace without per-request
purges. All signed response bytes matched in both cohorts for
stock and 8/12 KiB probe cutoffs.

| 4 KiB logical lane, 12 KiB probe | Stock GETs / bytes | First-touch GETs / bytes |
| --- | ---: | ---: |
| Ordinary cold | 48 / 786,432 | 55 / 840,267 |
| Ordinary mixed | 21 / 475,136 | 23 / 489,387 |
| zstd cold | 14 / 229,376 | 16 / 241,642 |
| zstd mixed | 4 / 65,536 | 4 / 65,536 |

Wholesale purging exposed more requests in the ordinary mixed
control than the previous precise serving purge, but did not
rescue the first-touch policy. Backend wire bytes and request
counts were unchanged or worse in every lane. No cache default
change. Valid pinned source inputs and the test procedure are
as in MA1996; use TestMA2000SignedWholesaleColdFirstTouch.
