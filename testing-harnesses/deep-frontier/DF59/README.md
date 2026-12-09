# DF59 · Content-addressed storage and digest execution (Q2: DF57–DF59)

**Source:** `research/next` da792220 (DF58 close); incumbent = claim a040e351. **Final engine:** `zeros3.go` sha256 dbfb305b…. No format, identity (object SHA-256, ETag, checksums, chunk digests), error text, publication order or durability barrier changed.
Host: 4 vCPU Xeon @2.3 GHz (SHA-NI, AVX-512) Firecracker guest, Go 1.27.0. No CPU PMU (software events only, checked once): evidence is process CPU time per op (`cpu-ns/op`, all goroutines, user+sys), wall time, B/op, allocs, held/retained heap, pprof CPU/alloc profiles and llvm-mca models of the built digest loops (raw/llvm-mca-digests.txt). Reference: perf-book c880e39.

## Cost map (raw/costmap-incumbent.txt)
Standard-library SHA-256 runs at 1.87 GB/s and MD5 at 0.84 GB/s. Ingest makes three digest passes (chunk SHA, object SHA, MD5), a floor of about 443 MB/s, and MD5 is 53% of that work. Repeat ingest ran at 1.3–1.8× that floor. The remainder was allocation of the owned buffer (D58-T), presence syscalls and claims (17% of loose/4KiB repeat), and GC. Novel lanes are fsync-bound. A 4 KiB PUT spends half its CPU in the two fsyncs (segment + journal: DF56 territory).

## Changes (zeros3.go, sections 3–4 and callers)
- **D58-T resolved.** Owned segment-route chunk buffers come from a size-class pool shared with the reusable chunker buffer and pack verification (`getClassBuf`/`putClassBuf`). The sink recycles them only after its last consumer has finished: the segment commit copies records before any member returns. They are also recycled at once when every chunk deduplicated, and disowned when txnpub moves the views into a root commit (IDEAS D59-O/B).
- **First-chunk digest.** The object digest consumes the first chunk, and its non-destructive `Sum` is that chunk's SHA-256, so the first chunk is hashed once (MA273 generalised: D59-F).
- **Presence.** `casStat` uses one stat for a present loose chunk when the digest's publication shard saw no claim or release meanwhile; otherwise the claimed re-stat runs as before (D59-Q). `chunkPath` keeps exact `filepath.Join` semantics with one allocation, appending clean hex names to a joined chunks directory (MA1-002 revisited: D59-J).
- **Verification buffers.** `verifyPackExact` run buffers are pooled and sized to the longest run. The pack-index reader is sized to the index (D57-V, D59-V); the readback itself is unchanged.
- **Redundant hashing.** Sync chunk upload and virtual-chunk materialisation no longer re-hash verified bytes (`casWriteSum`). Legacy copy batches each object's verified chunks (MA27-005: D59-W).
- **Bounded peer reads.** `readPeerBody` reads into doubling chunks capped at limit+1, allocates a declared length exactly (sync chunk fetches) and copies a complete answer once. Refusing an endless answer drops from 158 MB to 65 MB (315 MB to 65 MB in race builds). This was the deterministic race-lane failure of TestFB02 since FB-02; the first full authority-race lane found it (D59-T).

## Evidence (interleaved 5-round A/B, medians, DF58 incumbent → final; raw/ab-confirm-ingest-put.txt, A/A raw/aa-incumbent.txt; engine 379fdd27, which differs from the final one only in `readPeerBody`, called by no lane here)
| Lane | wall | CPU/op | B/op |
|---|---|---|---|
| seg repeat 4 KiB / 64 KiB / 768 KiB | **0.70 / 0.71 / 0.90** | **0.58 / 0.63 / 0.83** | 5176 → 424; 74 KB → 424; **1.05 MB → 2.6 KB** |
| seg edit (64 B changed) 64 KiB / 768 KiB | **0.83 / 0.91** | **0.82 / 0.90** | 82 KB → 4.7 KB; 1.06 MB → 8.5 KB |
| seg novel 4 KiB / 64 KiB / 768 KiB | 0.79 / 0.89 / 0.89 | 0.80 / 0.85 / 0.87 | 10 KB → 5.4 KB; 85 → 6.5 KB; 1.17 MB → 77 KB |
| loose repeat 4 KiB | **0.75** | **0.74** | 1835 → 1220 (17 → 11 allocs) |
| pack 4 MiB novel / edit | 0.98 / 1.03 | 0.96 / 1.03 | **2.72 MB → 0.34 MB**; 643 → 108 KB |
| signed PUT 256 KiB novel / repeat | **0.85 / 0.88** | **0.88 / 0.88** | 307 KB → 25 KB; 281 → 11 KB |
| signed PUT 4 KiB / 4 MiB novel | 0.94 / 0.97 | 0.99 / 0.98 | 16.7 → 12.2 KB; 1.20 → 0.28 MB |
- The A/A spread on fsync-bound novel lanes is ±10–18%. Loose novel (4 KiB and 8 MiB) read 1.07–1.12× in the 5-round run but 0.84–0.89× in a focused 9-round 3 s rerun, against A/A 1.02–1.11× (raw/ab-loose-novel-focus.txt): no change claimed either way. Large repeat lanes (loose 8 MiB, pack 4 MiB) sit at the digest floor: 0.99–1.01×.
- Memory (raw/memory-held-retained.txt, 256 paused requests): held KiB/request is unchanged from DF58 (4 KiB: 5.2–6.1; 64 KiB: 72.4–72.6; DF56 512). Cost: after a cold burst, the burst's buffers stay pooled until the second GC (D59-B).
- Cumulative DF56 → final (raw/panel-df56-vs-final.txt, 3 rounds): CPU 0.71–0.97× on repeat and edit lanes and 0.85–0.90× on signed PUT 256 KiB/4 MiB. B/op on pack 4 MiB novel goes 2.94 → 0.57 MB and on PUT 4 MiB novel 2.87 → 0.53 MB. Repeat-heavy segment allocation is back at DF56's level, with DF58's in-flight memory gains kept.

## Dispositions and handoffs (IDEAS.md)
Adopted: MA273 (generalised), MA1-002 (equivalent form), MA27-005. Already integrated: MA1-001, MA22-003/MA321. MA2-001 (open-time index CRC) is handed to the pack/index batch. Pipeline threshold for 1–32 MiB objects (D59-P): 2× faster at 1–2 clients, but +10–18% repeat CPU and 3–6% slower at saturation; handed to the pipeline batch. Multi-buffer digest interleaving (D59-M) needs assembly. Segment recovery double hash (D57-O, D59-R) is handed to the journal/pack batch. No audit branch merged.

## Book and tools applied
§2.1/2.6–2.7: interleaved A/B with A/A controls, rerunning an apparent regression until it resolved into noise, profiles one level deeper. §8.1–8.3: bytes allocated vs held vs retained, hidden zeroing (memclr) and GC cost of per-request buffers, pooling by size class. §9.1: llvm-mca shows both digests chain-bound, which is why removing a pass beats rescheduling one. Ch. 13: shard-local epochs under existing shard locks (no new shared line), and pipeline scaling at 1/2/4 clients.

## Qualification (final engine)
- **Root-qualify (strict):** PASS, 2381 = 2130 pass + 251 policy skip. That is the DF56 baseline (2112 + 248) plus 21 DF57–DF59 tests, with no status change. `validate.sh fast` PASS; costs and baseline refreshed (raw/qual-root.txt).
- **Authority lanes, all tests fresh, no acknowledgement used (raw/authority):** authority hook 2021 + 240, native 109 + 11; authority-race hook 2021 + 240, native 109 + 11. This was the first full race lane since 2026-11-19.
- **Authority attempt 1 (engine 379fdd27):** 1 + 5 hook-lane failures (raw/authority-attempt1/failures.txt). Same-batch DF58 vs DF59 under the hook + 2 hogs (raw/flakes, code/flake.sh): B4 10/100 vs 6/100, FB03 11/40 vs 11/40, DF55 scan (race) 9/40 vs 5/40, DF46 8/220 vs 16/220 (p = 0.14, watch D59-K). FB02 failed in every race build since DF56; fixed in the engine (D59-T). The acks prepared in raw/ack-authority.tsv were not needed on the final engine.
- **Targeted `-race`** (DF57–DF59, segment, sync, CAS, peer, ingest, publication tests): 347 pass + 12 skip (raw/race-targeted.txt). Mutants were killed for buffer recycling (D59-O) and the peer reader (D59-T).
- **Static (raw/static.txt):** gofmt, vet, stdlib-only with imports unchanged, reproducible build, source/test maps and producer identity (sums unchanged; `rgProducerSource` regenerated). The standalone build passes on linux amd64/arm64; darwin, windows and 386 fail identically on DF58. Every DF59 commit is by insightlabs38-pixel, with no trailers.
- **DF56 opt-in txn debt vs DF59 (raw/txn-mode.txt):** the full suite under `ZEROS3_PUBLICATION=txn` has 77 failures. Rerun alone on DF56/DF58/DF59, 75 fail on all three with identical assertions (DF56 debt), 1 fails only on DF56 and 1 was load. None is a DF59 regression.

## Reproduce
```
go test -c -o cand.test .   # incumbent: a040e351 + zeros3_df59_bench_test.go (DF56 panel: f8b0db08 + it + zeros3_df57_test.go)
testing-harnesses/deep-frontier/DF59/code/ab.sh inc.test cand.test 5 'DF59(Ingest|Put)$' 1s
DF59_MEMORY=256 ./cand.test -test.run 'TestDF59'; ZEROS3_INGEST_ABLATE=pipemin=1 ./cand.test -test.run '^$' -test.bench 'DF59IngestPar'  # D59-P
```
