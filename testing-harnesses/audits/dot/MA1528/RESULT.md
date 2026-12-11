# MA1528: single PUT versus multipart, with retry costs included

Pinned DF71/72 engine, Go 1.27/linux-amd64. Test changes only the local
threshold from 16 to 64 MiB for a 64,801,772 B release-derived byte
stream. Actual uploader and signer, loopback endpoint, verified exact
bytes per part and per signed payload digest, plus multipart completion
ETags/order. 18 exact uploads. A fixed endpoint response delay is
**not** a measured WAN and does not shape bandwidth.

| Endpoint delay | 64 MiB vs 16 MiB paired wall | Received payload bytes |
|---|---|---:|
| 1 ms | 0.85 / 1.76 / 1.58 | both 64,801,772 |
| 100 ms | 0.61 / 0.56 / 0.59 | both 64,801,772 |
| 100 ms, one 429 retry | 0.56 / 0.79 / 0.63 | 129,603,544 vs 81,578,988 |

The low-delay lane does not support a speed win. The high-delay
loopback lane favors fewer serial control requests, as expected.
One whole-object retry sends 48.0 MB more than retrying one part; at
125 MiB/s that extra serialized transfer alone is about 366 ms. Keep
the default and avoid claiming the high-delay loopback win translates
to bandwidth-limited providers. See [LR517](../LR517/RESULT.md).
