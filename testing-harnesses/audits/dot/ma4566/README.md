# MA4566: packet-size hint helps only the declared middle case

Twelve real signed file-backed native manifest fetches per cell. Every
body matched the emitted manifest; missing files did not verify.
The process measurement includes both loopback peer and client.

| Response | Stock alloc | Broad reuse alloc |
| --- | ---: | ---: |
| Declared 295,056 B | 11.87 MB | 7.45 MB |
| Chunked 295,056 B | 11.86 MB | 13.75 MB |
| Declared 1,327,249 B | 53.28 MB | 57.40 MB |
| Chunked 1,327,249 B | 53.29 MB | 57.41 MB |

The 719-byte case was around 0.2 MB per cell in both arms. Race checks
were exact; race allocation patterns differ and do not establish
deployment speed. Because the unknown and larger arms regressed in
ordinary allocation, this broad variant is not selected. Restricting
the existing bounded reader to the successful, declared middle
envelope is a separate clean qualification in MA4576.
