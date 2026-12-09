# DF58 · Classical CDC: computational and streaming frontier

**Source:** `research/next` 6b7c494c (DF57 close); incumbent engine = claim 6ee7ae05. **Final engine:** `zeros3.go` sha256 89cf5738…. Frozen CDC v1 table, masks, min/target/max, first-hit order and every boundary, digest, manifest and stored object are unchanged (raw/boundary-differential.txt).
Host: 4 vCPU Xeon @2.3 GHz (AVX-512, SHA-NI) Firecracker guest, Go 1.27.0 linux/amd64; no CPU PMU and no `perf` (checked once), so evidence is CPU/wall time, allocation, CPU profiles, a replay model and static listings. Reference: perf-book (dendibakh) revision c880e397.

## Changes (zeros3.go, section 3 and its callers)
- **Scanner.** `cdcScan(p, hash, mask)` keeps MA276's exact modulo-2⁶⁴ reassociation in full form (h_k = hash<<(k+1) + t_k, t_k from the step's own bytes: one shift+add carried per four bytes) and indexes from zero below len-3, so every load is proven in bounds and the caller's offset is not live in the loop. The incumbent loop had four dependent shift-adds plus three bounds checks and two moves per step; the listing is now check-free (`-d=ssa/check_bce`).
- **Resumable search.** `cdcCut(d, i, hash)` continues a chunk's search from where it stopped (forced max included) and returns the cut or the resume state; `findCDCBoundary(data)` is its one-shot form (unused `eof` parameter removed).
- **Chunker.** `nextView` reads only when the buffered bytes hold no cut and resumes the search, instead of filling 256 KiB first: each byte is scanned once under any fragmentation, compaction moves only the unfinished chunk, and the first chunk leaves after its cut arrives. A source returning (0, nil) 100 times in a row now fails with `io.ErrNoProgress` (the incumbent spun forever). The copying `next()` wrapper is gone.
- **Ownership.** Small known-size bodies (segment path) chunk into an owned buffer of their own size (first buffer ≤ 512 KiB; more input continues in fresh buffers, never over emitted bytes), and `segSink` keeps those views instead of copying each chunk (D57-C copy). Other callers keep the pooled 512 KiB buffer.
- **Pipelined ingest** carries the search state across 768 KiB batches, so the batch tail is the unfinished chunk, not up to 256 KiB.
- **Callers.** MA321 adopted: local sync scanning hashes borrowed views and releases the pool buffer. `repBuilder.putStream/putCDC` and `rgGraph.canonAttach` now release their pool buffers.

## Evidence (interleaved alternating A/B, medians; A/A incumbent control alongside)
| Workload | candidate / incumbent | A/A |
|---|---|---|
| Scanner, 8 MiB: random / source / Go binary / zeros / periodic records (8 rounds) | **0.571 / 0.623 / 0.638 / 0.686 / 0.849** | 0.93–1.13 |
| Stream enumeration, 8 MiB, reads whole / 1 / 16 / 64 KiB (random; source) | **0.571 / 0.895 / 0.837 / 0.658; 0.706 / 0.584 / 0.546 / 0.745** | 0.96–1.03 |
| Serial ingest, exact repeat 8 MiB (CPU-bound) | 0.962; scanner CPU 0.26–0.29 s → 0.04–0.22 s (median 0.14) per 60 ops | 1.036 |
| Pipelined novel 48 MiB / segment novel 4 KiB, 64 KiB | 0.939 / 0.943, 0.953 | — |
| Signed PUT, server only, novel 4 KiB / 256 KiB / 4 MiB (fsync-bound) | 0.996 / 0.974 / 0.921 | — |
| Heap held by 256 paused PUTs, 4 KiB; 64 KiB (raw/inflight-memory.txt) | **512.9 → 5.9; 512.5 → 72.7 KiB/request** | — |
| Bytes moved per input byte (replay, 32 MiB) / input before first chunk at 1–64 KiB reads | **0.35–0.71 → 0.09–0.19** / 256 KiB → 23–66 KiB | — |
- Lab (raw/lab-variants.txt, 31 rotated rounds pinned): MA276 alone 0.89x; serial chain with BCE 1.0x; selected form 0.57–0.75x. Variants rejected or marginal: IDEAS D58-G/I/K/M/J/D.
- Profiles: serial repeat ingest after DF58 is SHA-256 37%, MD5 34%, scanner 14%, memmove 4% (DF59, IDEAS D58-H1). Durable PUT wall time stays fsync-bound.
- Cost: an all-repeat segment PUT now allocates its object size (≤ 1 MiB) where the incumbent reused the pool (IDEAS D58-T); seg/768KiB mostly-repeat B/op 164 KB → 1.07 MB, time unchanged.
- Noise: unexplained ~1.3–1.5x per-byte slowdown on low-entropy input on both engines (IDEAS D58-P).

## Audit dispositions
MA276 adopted and extended (bounds-check-free form). MA277 not repeated (8-byte F groups tried as a different structure: marginal, D58-K). LR1's shifted-table test generalised to four-byte prefix sums: mixed, not adopted (D58-M); LR1-002 grouped tests not repeated. MA278 superseded by DF58's own ingest measurements. MA321 adopted. MA431/432 run skipping stays rejected. LR215/LR301/MA301/LR174 out of scope (format or placement). No Duet findings exist on any reachable branch. No audit branch was merged.

## Book sections applied
§2.1/2.6–2.7 (noise, microbenchmarks, active benchmarking: pinned rotated rounds, A/A controls, profiles one level deeper, investigation of the GET-heap and low-entropy anomalies), §9.1 (critical-path latency vs throughput: the carried chain is shift+add per four bytes, the rest is off-chain), §9.3 (unrolling only to break the loop-carried dependency; loop overhead and bounds checks), chapter 10 (cut branches are almost never taken: cost is uop count, so multiple-tests-single-branch does not pay in scalar Go), §8.1–8.2 (bytes moved, buffer ownership, allocation and pool retention).

## Qualification (final source)
Run on the final binary: 35 test families, 1,099 pass, 0 fail, 77 skip (raw/qual.txt); `-race` over the CDC, ingest, sync, segment, streaming and pipe tests passes (raw/race.txt); FuzzDF58Cut, 120 s, 967k executions against the byte-at-a-time oracle, passes (raw/fuzz.txt). Covered: Oracle and incumbent differential of all boundary sequences (5 corpora, scanner and chunker under 4 read patterns: identical), byte-at-a-time oracle across thresholds, mask switch, forced max, constant runs and six read styles, resumed full state vs one-shot and direct roll (4,000 trials), owned-view stability, reader edges (no progress, errors with and without data, empty), every ingest path (loose, segment with short/long hints, pipelined) under fragmentation, golden vectors, sync/ingest parity. gofmt, vet, standalone stdlib build (linux amd64/arm64; darwin, windows and 386 fail identically on the incumbent), source/test maps, producer identity (sums unchanged; rgProducerSource regenerated). Full root-qualify and authority lanes deferred to DF59.

## Reproduce
```
go test -c -o cand.test .            # incumbent: 6ee7ae05 + zeros3_df58_bench_test.go + a df58Cut shim calling findCDCBoundary(d, true)
testing-harnesses/deep-frontier/DF58/code/ab.sh $PWD/inc.test $PWD/cand.test 8 'DF58(Scan|Stream)' 12x
DF58_DIGEST=1 ./cand.test -test.run TestDF58BoundaryDigest; DF58_INFLIGHT=256 ./cand.test -test.run TestDF58InflightMemory
cp testing-harnesses/deep-frontier/DF58/code/df58_lab_test.go.txt zeros3_df58_lab_test.go; DF58_LAB=31 DF58_ORDER=random go test -run DF58LabTime .
```
