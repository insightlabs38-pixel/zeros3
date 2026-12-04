# MA24: cheaper namespace projections, exact wire proofs

**EFFECTIVE.** Five compatible patch components against qualified DF32 `923d85ad`. Compact small projections, skip empty branches at build, remove generic map propagation for small and large edit sets, avoid temporary short-key encoding, and only track matching digests in repair annotation. No protocol, disk or CLI change. The remote branch carries tested patch files, not an applied engine commit.

| Matched measured lane | Stock | Research stack |
|---|---:|---:|
| Cold 64-row construction | 1.17 ms; 2.28 MB/op | 0.14 ms; 0.21 MB/op |
| Cold 1,024-row construction | 2.09 ms; 2.92 MB/op | 1.56 ms; 1.17 MB/op |
| Cold 131,072-row construction | 129 ms; 74.5 MB/op | 114 ms; 47.2 MB/op |
| Eight diffuse edits, read-only fold | 22.2 µs; 5.31 KB/op | 17.6 µs; 1.48 KB/op |
| 128 diffuse edits | 242 µs; 71.0 KB/op | 201 µs; 31.6 KB/op |
| 2,048 diffuse edits | 2.78 ms; 829 KB/op | 2.19 ms; 498 KB/op |
| Single edit, clean leaf | 2.88 µs; 1.60 KB/op | 1.99 µs; 0 B/op |
| Two 32-byte key hashes | 476 ns; 384 B/op | 348 ns; 0 B/op |
| Healthy repair annotation, nine native objects | 254 KB/op | 222 KB/op |

Median matched screens use five repetitions and unchanged input shape. The combined performance screen included two unrelated bookkeeping trials not selected; neither runs in the tree benchmarks above. Qualification used the exact selected set. No claim of better request tail latency or a large dense tree's resident bytes. At 64 objects the resident footprint was ~2.25 MB down to ~0.19 MB; at 1,024, ~2.42 MB down to ~0.87 MB. Dense trees bypass initial sparse allocation; an existing sparsely growing tree promotes just once. Go archive controls used 14,476 genuine path names with synthetic values.

At one million rows, stock and the exact final patch emitted identical application wire byte counts, rounds and peer-request counts for 0, 1, 1,000 and 100,000 edits. The million-row protocol simulation is not a signed network run; smaller native signed cases qualify the request path separately. All proof checks remain enabled.

## Alternatives not selected
- Empty-ancestor elision alone helps CPU but leaves the fixed 2.1 MB last hash level resident; the selected compact representation contains the elision.
- Clearing a reusable dry-run set and storing first-use object generation both predicted the same native signed bytes across 8/64/256 objects. Whole signed allocation changed by at most ~1%. The dry-run remains unchanged.
- Moving scope prefix construction outside the healthy journal iterator left measured allocations identical in both tested sizes. No need to claim a compiler-independent saving.
- Direct staging for a definite-size authority closure produced identical native 15,968-byte signed uploads, exact destination bodies, and no whole-process gain across 15 cases per arm. Keep existing spool path. The candidate is preserved, including its cap and signed content-length handling.

Qualification: 26 focused tests (36 with subtests), 10 race-enabled tests and 11 carry-over tests with MA21–23 all passed. Standalone Go 1.27 build also passed.
See [method](METHOD.md), [review map](REVIEW.tsv), [reproduction](REPRODUCE.md), and [the exact patch](patches/selected.stack.patch). Full root suite, WAN latency and power loss were not qualified. Run current-head requalification before integrating.
