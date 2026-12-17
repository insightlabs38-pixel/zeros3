# MA4876 result: active compact current-object describe

Pinned DF123/124 on ext4, regular and race builds. Signed TLS HTTP/2 returned
identical bytes and explicit length in every arm. The 512 MiB stream held
8,193 chunk references and returned a 762,296-byte descriptor. Actual writer
entry counted once for each wide candidate request, never on either buffered
known-length control or on the 2 MiB and closure controls. MA4870 did not
activate this branch; its earlier numbers are not performance evidence.

Process medians below combine both buffered arms per lane. Wins compare
the candidate with *both* controls within the same round. Batches measure
server plus client; TotalAlloc is not peak memory.

| Lane | Measure | Buffered | Compact | Wins (5) |
|---|---|---:|---:|---:|
| focus | Allocated (MB) | 7.946 | 0.840 | 5/5 |
| focus | Process CPU (ms) | 8.014 | 2.957 | 5/5 |
| focus | Wall (ms) | 6.003 | 1.921 | 5/5 |
| race | Allocated (MB) | 7.950 | 0.998 | 5/5 |
| race | Process CPU (ms) | 59.616 | 32.403 | 4/5 |
| race | Wall (ms) | 52.254 | 19.651 | 5/5 |

No default change. Follow up with different stream chunking, escaped metadata,
early client close and repeated requests sharing one multiplexed transport.
Retained, snapshot, and closure paths are unchanged by this candidate.
