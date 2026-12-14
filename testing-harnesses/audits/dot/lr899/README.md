# LR899: Public CDN traces do not replicate the 4 KiB remote cohort

Use the original [Meta CacheLib workload releases](https://cachelib.org/docs/Cache_Library_User_Guides/Cachebench_FB_HW_eval/#list-of-traces)
and the [trace field descriptions](https://github.com/cacheMon/cache_dataset#meta-cdn-request-traces).
Freeze the first 8 MiB and another 8 MiB aligned at one-third
of each original CSV, from 2025 Seattle and 2023 NHA. All four
HTTP 206 byte intervals and SHA-256 hashes are pinned in
[fetch.py](fetch.py); no production identifiers or raw rows are
copied here. Discard incomplete boundary rows and malformed
or out-of-object spans. Preserve recorded millisecond gaps.
Compare same anonymized ID and length, both all events and the
stricter subset of observed CDN misses.

| Source slice | All rows | Miss ranges ≤64 KiB | Exact logical repeats ≤20 ms | Any rounded 16 KiB page overlap ≤20 ms |
|---|---:|---:|---:|---:|
| Seattle 2025 prefix | 43,260 | 764 | 0 | 2 |
| Seattle 2025 holdout | 43,259 | 641 | 0 | 1 |
| NHA 2023 prefix | 50,625 | 2,114 | 0 | 0 |
| NHA 2023 holdout | 52,029 | 1,767 | 0 | 0 |

NHA did have 479 and 158 exact repeated miss ranges at 20 ms
without a size cap. All were over 64 KiB. Among miss ranges at
most 4 KiB, 0 of 169 matched exactly in that time, and one
Seattle holdout request had logical page overlap. At 1 second
the ≤64 KiB prefixes each have one exact repeat; neither holdout
has one. The positive loopback cohort is valid but these
independent samples do not support projecting fleet-wide
savings from it.

This is a narrow workload check, not a replay or representation
of object-store arrivals: the CDN traces are sampled and combine
requests from multiple hosts with unequal time coverage. An
edge miss is not necessarily an origin fetch. A repeated
logical range or rounded page is not a physical pack range;
a request larger than 64 KiB may also have smaller partial
chunks at its edges. No codec, network latency, cache hit
rate or instance-wide default conclusion is drawn.

Reproduce: run `python3 fetch.py`, `python3 -m unittest -v`
and `python3 analyze.py` here. [Raw aggregate counts](raw/logical-window.jsonl)
and [boundary tests](raw/self-test.log) cover four size bands
and seven time windows. MA3286 remains the positive signed
fixture and LR898 exercises codec transfer separately.
