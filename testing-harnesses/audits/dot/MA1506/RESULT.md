# MA1506: guard raw sidecar co-reading on three release archives

Compare the guarded native builder against stock over packed bytes from three original gzip release archives. The gate requires an all-raw pack and at least 95% of pack bytes in records large enough to index, with at least 1 MiB indexed. A tiny-record control uses the same jq bytes but should stay on stock. Seven alternating pairs per fixture; all 56 index outputs or no-index outcomes were exact, with the full pack and separate record/block proofs still calculated.

| Fixture | File-layer bytes, stock → guarded | Process CPU, stock → guarded | CPU pairs faster |
|---|---:|---:|---:|
| curl 8.14.1 | 8.51→4.26 MB | 9.43→8.60 ms | 6/7 |
| jq 1.8.1 | 2.82→1.41 MB | 3.10→2.89 ms | 5/7 |
| nginx 1.28.0 | 2.56→1.28 MB | 2.86→2.77 ms | 4/7 |
| jq tiny control | 1.44→1.44 MB | stock fallback | Not selected |

This holds the 50% file-layer read reduction outside the synthetic development corpus. Speed evidence is clearest on the largest archive; small timings are mixed. The byte results do not claim physical-device or network savings. Keep the broader gate experimental; test independent larger files before using a default, and include a signed mock offload lifecycle before any production recommendation.

Reproduce by applying the test-only engine diff at DF71/72, adding the probe/holdout Go files and the MA1502 and MA1504 Go test helpers. Set `MA1506_WORKSPACE` to a fixture directory containing `lr430/inputs/{curl-8.14.1,nginx-1.28.0}.tar.gz` and `lr442/inputs/jq-1.8.1.tar.gz`. Use the [LR508 input links and hashes](../LR508/RESULT.md). The receipt includes exact archive hashes; add the probe file to the package test, not a production binary.
