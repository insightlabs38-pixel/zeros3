# MA4742 complete: exact rewrite transport and overlap after expiry

Stock manual repack directly from one offloaded cold pack, not a
recall. DF121/122 exact owner. The 32-record fixture starts at
198,864 remote bytes; keeping it without rewrite remains 198,864
in every nonempty control. At 1/8/24 survivors, signed readback
matched after reopening the local replacement and reopening after
offload and collection. Deep verify passed, and ordinary/race
transport and storage rows matched exactly across all six cells.

| Survivors | Source GET body bytes | Local pack write | Replacement upload and proof (each) | Peak and positive-grace remote bytes | After collection |
|---|---:|---:|---:|---:|---:|
| 1 | 16,384 | 6,292 | 6,292 | 205,156 | 6,292 |
| 8 | 114,688 | 49,776 | 49,776 | 248,640 | 49,776 |
| 24 | 198,864 | 149,168 | 149,168 | 348,032 | 149,168 |

Source GET totals count actual response bytes from the signed test
endpoint (disk cache absent). A positive grace retained both bodies;
zero grace then collected exactly the old one, with the new one
still readable. No power-loss or provider cost assertion.

The existing DF118 price estimates two equivalent live-byte reads.
Using replacement bytes as the nominal live-byte proxy, actual
source-plus-verification bytes were 1.80×, 1.65× and 1.17× that
estimate. This is an observed transport discrepancy, not a proof
that a real pricing decision flips; page residency, request counts
and the maintenance rewrite path still matter. MA4746 separates
read-ahead, page rounding and spatial distribution.
