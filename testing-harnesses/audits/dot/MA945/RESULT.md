# MA945: signed ZIP stored ranges confirm large canonical over-read
1,920 exact signed loopback ranges, both source-backed ZIPs, all original Content-Range and bytes, observed native ZIP reader routes and validated canonical plaintext pinned in authority. Retain independently measured raw canonical body bytes, not physical reads or WAN. Small CPU timers are noisy; use body bytes, allocated bytes and paired wall for interpretation.

| Large archive lane | Original canonical bytes/request | Final STORED cap | Paired wall | Allocated bytes |
|----|----:|----:|----:|----:|
| Early 4 KiB STORED | 3,410,272 | 4,096 | .236 | .081 |
| Mid 4 KiB STORED | 631,614 | 4,096 | .558 | .333 |
| Header-to-STORED 4 KiB | 3,410,579 | 4,073 | .185 | .083 |

The direct single-STORED bypass is not needed for the crossing win. Raw directory still reads no canonical bytes, and DEFLATE geometry is unchanged. Small wall controls were mixed; choose the terminal cap only for large STORED entries in MA949. Preserve all body checks, native worker/error order and format. This result is not disk-cold and does not claim CPU speedups from submillisecond zero samples.
