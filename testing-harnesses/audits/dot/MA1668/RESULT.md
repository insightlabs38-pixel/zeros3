# MA1668 | Profile verified timestamps on signed LIST

Each store has 768 real objects, including 46 wide chunk-roster cases, with matching content distributions and a full native checkpoint. Stock DF77/78, two separate stores (persisted compact binary or legacy JSON), warm signed list for approximately 900 ms. Within each lane every full response matched the first signed XML; fingerprints differ between stores because object creation timestamps and identities were independently generated.

| Manifest form | Complete signed requests | Cumulative allocation/request | Sampled allocation in packed read buffers |
|---|---:|---:|---:|
| Default compact binary | 494 | 1.06 MB | 33% |
| Legacy JSON | 117 | 2.21 MB | 50% |

Pack-record read buffers were the largest sampled allocation site in both formats. Legacy additionally materialized JSON arrays and strings and spent substantial sampled CPU in the JSON scanner. The separate compiled-profile receipts use their corresponding executable. This isn't a format-migration benchmark, a cold/disk measurement, or a claim that general listings take either lane's exact rate.

The next trial reuses strictly request-local packed-read scratch for synchronous timestamp extraction while retaining every header, hash, decoding, and error check. No manifest cache-policy or persistence change.
