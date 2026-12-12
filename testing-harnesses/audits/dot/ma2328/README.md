# MA2328: compact in-memory verified sidecar directory

DF82/83 source pinned at 0796cc9ed88035b0f0ab2eb330faddd6a65dd936. The reader retained both the verified serialized sidecar and one 40-byte Go directory row per entry. Reuse serialized kind/offset bytes and keep an 8-byte start vector with a terminal element. A second variant uses separate dense offset heads (16 bytes per entry plus one terminal element) to avoid reading the full serialized rows during binary search. Whole index bounds, tiling, offset ordering and digest verification are unchanged. No disk-format or cache-limit changes.

| Directory layout | Parser allocation vs stock on genuine stubs | Raw sidecar + directory savings | Genuine lookup CPU |
| --- | ---: | ---: | ---: |
| Starts only | 69–74% lower | 4–6% | Mostly lower; one fixture slower |
| Starts + offset heads | 52–57% lower | 3–5% | 16–22% lower |

Eight genuine sidecars came from offloaded nginx and zstd release-derived packs. 4,096- and 65,536-row controls stitched authentic entries into separately labeled synthetic directories. At 65,536 entries the directory arrays were 2.50 MiB stock, 0.50 MiB starts-only and 1.00 MiB dense, excluding the identical serialized sidecar. Every parsed entry matched kind, offset, length, payload and slice bound. Repeated hit/miss lookup streams matched their stock fingerprint; truncated format controls were refused. Two stock labels and seven interleaved replicates. No end-to-end speedup or RSS claim; signed read effects and cache-accounting policy are next.

Run `bash ma2328/fetch-fixtures.sh` and `bash ma2328/run.sh` after preparing the pinned root test base. Restore raw log by joining `raw/native.log.gz.b64.part-*` in order, decoding base64 and gunzipping, then checking `raw/native.log.sha256`. Analyze with `python3 ma2328/analyze.py ma2328/raw/native.log`.
