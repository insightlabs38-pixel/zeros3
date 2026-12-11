# MA1379: signed LIST XML reuse under 1, 4 and 16 clients

Same store and signed loopback application test, with MA1376's bounded two-slot experiment off or on. Six workload/concurrency lanes and seven counterbalanced rounds each; all 4,704 timed response digests and the equally sized warm-up runs matched. The mixed lanes alternate two large LISTs with small LIST and GET control responses. Windows below are medians of per-round p95s, not production network latency.

| Clients / workload | Allocation per response | LIST p95 | Wall per completed response faster |
|---|---:|---:|---:|
| 1 wide | 357→127 KB | 1.22→0.85 ms | 7/7 |
| 4 wide | 359→128 KB | 3.66→2.27 ms | 7/7 |
| 16 wide | 360→135 KB | 13.18→12.59 ms | 7/7 |
| 1 mixed | 205→90 KB | 1.14→0.91 ms | 5/7 |
| 4 mixed | 206→91 KB | 3.11→2.46 ms | 6/7 |
| 16 mixed | 207→93 KB | 7.03→5.87 ms | 7/7 |

Mixed small LIST/GET median p95 did not regress in these rounds. The savings were 55–64% of timed allocated bytes across the six lanes. The candidate holds at most 512 KiB of idle buffers per process; this is not a claim about total active-request peak memory. Go's own [HTTP/2 write-buffer lifecycle change](https://go.googlesource.com/go.git/+/128a36cf0367c46daff2528de89da4225f001dcd) illustrates minimizing retention while idle, but does not benchmark ZeroS3. Standalone clean qualification and race/build checks follow.
