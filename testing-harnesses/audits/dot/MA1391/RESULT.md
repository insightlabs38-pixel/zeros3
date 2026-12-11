# MA1391: real signed LIST with a bounded key-order reader

Test-only reader layered on MA1386 and LR473 staging. Sample adjacent hot manifest records; if six of eight stitch and the sampled entries are not already fully served by cache, read at most 16 KiB at a time in LIST order. Each record still goes through header checks, strict decode, digest check and compact manifest parsing, with ordinary fallback on an unusable window before any reply is written. No full array of locator rows is retained. Existing LIST/XML order is unchanged.

All 144 signed timed XML digests matched on copy-identical inputs (ordinary and ranked packs; 100 and 1,000 keys; plain and rich/overwrite cases). All reopened stores passed deep verification.

| Ranked 1,000-key case | Accepted windows, median | Signed median ordinary-reader → bounded | Allocation | Bounded faster |
|---|---:|---:|---:|---:|
| Plain mixed body size | 8 | 1.70→1.34 ms | 189→196 KB | 7/9 |
| Rich metadata and earlier versions | 7 | 2.50→2.40 ms | 200→207 KB | 7/9 |

All ordinary-layout and 100-key lanes rejected the new reader. Window counts omit individual fallback reads, and this test is warm local serving, not cold disk or a remote-region claim. The rich case is decode-heavy, so it does not inherit the decoder-only microbenchmark's full gain. Preserve as an experimental read path: scale, concurrent retirement, instrumentation parity, layout write costs and memory/short-page tradeoffs still matter before a default decision.
