# DF248: vector fields of typed collections, and exact nearest rows (section 16zz10, `zeros3 typed nearest`)

Contributor slot 1 of DF248-DF251; DF251 integrates and runs the gates. Pin research/next 9df15d57. Candidate zeros3.go blob bb4a9e95. Host 4 vCPU
(2.3 GHz), 15 GiB, ext4, Go 1.27.5. Read: 16zz4-16zz9, 16zz3, Faiss wiki (flat indexes, metrics), ann-benchmarks' data and definitions, Arrow fixed-size lists, PDX
(vertical layouts). Nothing ported.

## Gap and choice
A typed row could hold a vector only as `binary`: no dimension, no finite check, no distance, and a row over 1 KiB put it into a chunk of its own. Compared: (a) bytes in
the row; (b) a record per vector; (c) **packed blocks of many vectors apart from the rows, in the same map under the same root**, the row naming its
vector by SHA-256. Taken: (c). One rename still commits rows and vectors; forks, diffs, archives, indexes and gc go on as they were.

## What was built (exact bytes: the section's head comment)
- **Types** `vector(float32|float64,D)`, `sparse(..,D)`: length, finiteness, index order checked; null or missing allowed; JSON arrays, `{"17":0.5}`, or base64.
- **Blocks** of about 64 KiB, cut by keys and sizes alone: equal rows give equal contents by any history. Each block takes the least exact coding: SIFT,
  Fashion-MNIST and word counts are stored as bytes, float64 from a float32 model as float32, all given back to the bit.
- **Distance, defined to the bit**: l2sq, ip (negative), cosine; eight float64 sums in a fixed order, nothing fused. Definition, kernels, early stop, byte and
  sparse forms agree exactly; sparse equals dense. Vectors of length 0 have no cosine: left out and counted; such a query is refused.
- **Nearest**: k and/or a radius, many queries at once, ties by key, over all rows or those an expression of 16zz9 selects; bound to generation and contents.
- **Everything around**: update, drop, merge by row (blocks made anew), transactions, import admission, archives, owners, HTTP, CLI; files in and out: .npy, .fvecs,
  .bvecs, CSR .npz, with the rows' other fields beside them. Feature `recordsvector` and root version 3 fence older builds.

## Results (raw/lab.jsonl; medians, ms; k=10; cold = nothing in the page cache; a process per arm)
| | SIFT 998k x128 | GloVe 1.18M x100 | Fashion 58k x784 | DBpedia 36k x1536 f64 | NIPS, 934 sparse |
|---|---|---|---|---|---|
| bytes a row: blocks / `binary` rows / source | **173** / 540 / 512 | 445 / **422** / 400 | **835** / 3323 / 3136 | **6225** / 12478 / 12288 | **1079** / 4114 / 3980 |
| warm query: blocks / `binary` rows | **10-13** / 1008 | **139** / 1190 | **2.7** / 276 | **23** / 605 | **0.3** / 11 |
| cold query: blocks / `binary` rows | **151-167** / 1423 | **475** / 1562 | **47-52** / 459 | **235** / 907 | **1.5** / 13 |
| one core: blocks / the array in memory, same kernels | 39-41 / 92 | 482 / 210 | 6.7 / 13 | 90 / 66 | 0.8 / 4.4 |
| Faiss flat (SIMD, in memory): 1 query, 4 threads | 43 | **19** | 8 | **7** | - |
| 100 queries together: blocks / Faiss | 657 / **103** | 2079 / **74** | 140 / **24** | 795 / **25** | 27 / - |
| one row of 1000 selected | 0.9 | 1.1 | 0.12 | 0.11 | 0.03 |
| 20 scattered updates: blocks / `binary` rows | 8 (795 KB) / **3** (257 KB) | 11 (1364) / **3** (264) | 5 (662) / **2** (346) | 7 (1004) / **3** (509) | 4 (380) / **1** (159) |
| load, s: blocks / `binary` rows | 2.7 / 2.1 | 2.7 / 2.3 | 0.5 / 0.65 | 1.1 / 1.3 | - |

- A/A: bytes equal, medians within 26% (one update p95 of 40 against 8 ms). `binary` has the 32 MiB node cache, blocks one of up to 256 MiB: the cold row is the fair one.
- Peak memory of queries 140-370 MiB where the blocks fit the cache, 680-1020 MiB (garbage of blocks read again) where not. Load: 0.2-0.65 GiB over the source in memory.
- Blocks of 16 KiB halve the updates (4.5 ms) and triple a warm SIFT query (42); 256 KiB give 8.3 and 22-26 ms. 64 KiB stays. Chosen and measured on the same sets.
- First version: every block hashed twice, norms for whole blocks, slow coding; fixed after profiles (updates 11 to 8 ms, GloVe warm 163 to 139).

## Proof (raw/)
- external.txt, NumPy without engine code: every block of six whole sets decoded and equal to the source, exports equal, 75 sampled queries equal in rows, order and bits;
  by the released command **169,989 of 170,000 published neighbours**, the 11 others at the published distance to within its float32.
- tests.txt: 12 new tests and a fuzz target beside 71 existing ones, retire-all, race, fuzz (296k). defects.txt: 40 of 40 planted defects found. The first round missed four, and the tests were extended.
  Looking into one of them showed a real defect: a filter answered by an index stopped at 65,536 rows and still said complete. Fixed (TestDF248Selected).
- Also found by tests or judges: an import after a good generation let a vector stay whose row no longer named it (fixed); the lab overwrote its own KOS queries (fixed, run again).
- Fixed in 16zz4: a root read back from JSON lost its digests, so `typed load` printed zeros for contents and commitment.

## Negatives and limits
- **Where elements are true float32, blocks cost space**: GloVe +5% against plain rows (32-byte digest and the key again). Updates write 2-5 times more.
- **Faiss is 3-7 times faster on float32 and 6-32 times on many queries**: Go without SIMD, one float64 at a time. We are even only where byte coding and the early stop bite.
  Columns instead of rows (SoA) gained nothing in Go; cosine and ip cannot stop early.
- Every query reads what the 256 MiB cache does not hold. A search takes all idle cores; S3 latency beside it was not measured.
- A merge brings at most 256 MiB of vectors. A vector field has no default, no widening, no ordered index. Explicit zeros of a sparse matrix are dropped on import.
- -0 and 0 are the same distance but different bytes. float64 is bounded at 2^480.
- No power loss, one host, one architecture: that other machines give the same bits rests on the definition and Go's conversion rule, not on a run.
