# MA2321: equal-total-budget range reserve sweep

Test-only 0/64/128/256 KiB verified-span reserves, carved from 2/8 MiB decoded cache. Two release datasets, 1 Gbit/s shaped loopback, 8 clients, five 48-request waves, three interleaved replicates, five arms including two stock labels. All 57,600 signed statuses, response bytes and Content-Range values matched, including the absence of a range header on whole GET. Disk cache was disabled.

| Trace | 64 KiB fewer remote bytes | 128 KiB fewer | 256 KiB fewer |
| --- | ---: | ---: | ---: |
| Same 4 KiB | 0–2% | 10–16% | 11–20% |
| Bursty | 0% | 4–8% | 5–8% |
| Half whole, half repeated 4 KiB | 6–8% | 10–11% | 10–11% |
| Whole only | 0% | 0% | 0% |

The 2 MiB zstd whole-only lane's stock labels had median 343 and 340 whole-cache hits; the 256 KiB reserve left 267 hits, while the 128 KiB reserve left 337. In that lane the 256 KiB candidate used 15–18% more CPU against both labels. The nginx equivalent lane moved the other way in whole hits (128 stock vs 151 at 256 KiB). The 8 MiB whole-only fixtures showed nearly identical whole-cache counters across reserves even where wall samples diverged. See MA2322 for the distinct per-shard capacity check. Prefer 128 KiB as the next low-budget candidate instead of a blanket 256 KiB rollout, with the loss of some all-short-range benefit explicit; this sweep does not deploy it or establish optimal sizing.

Reproduce using MA2317, MA2318, MA2320 and the pinned DF82/83 launcher, then `bash ma2321/run.sh`. Verify the raw log by concatenating `raw/native.log.gz.b64.part-*`, base64-decoding then gunzipping and checking `raw/native.log.sha256`. Receipt analyzers: `python3 ma2320/analyze.py ma2321/raw/native.log 2321`, `python3 ma2321/chunk-summary.py ma2321/raw/native.log`.
