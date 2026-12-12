# MA2322: isolated whole-cache record threshold

Offload real cold packs filled with pinned release ballast, then use signed whole GETs for 109, 116 and 123 KiB single-CDC-chunk slices from the same source tarballs. Test keys resolved locally; these controls identify the reserve's effect on unrelated hot content in an offload-enabled store, not a network-path gain. The fixtures use four distinct cache shards per size. All 3,600 signed bodies/statuses and the expected admission behavior matched across repeats and A/A controls.

| Reservation at 2 MiB | Per whole-cache shard | 109 KiB | 116 KiB | 123 KiB |
| --- | ---: | --- | --- | --- |
| 0 | 128 KiB | Yes | Yes | Yes |
| 64 KiB | 124 KiB | Yes | Yes | Yes |
| 128 KiB | 120 KiB | Yes | Yes | No |
| 256 KiB | 112 KiB | Yes | No | No |

Admission includes the incumbent's 128-byte extra charge; there were no capacity collisions between these keys. First harness attempts lacked either enough ballast to create real packs or the erroneous expectation that these particular test keys must fetch remotely. Final test verified that cold ballast was offloaded and that the chosen whole reads are exact regardless of whether they resolve locally.

Run `bash ma2322/run.sh` with the prior pinned fixtures and harness. Concatenate raw gzip/base64 parts in lexical order, decode and gunzip, check `raw/native.log.sha256`, then run `python3 ma2322/analyze.py ma2322/raw/native.log`.
