# DF60 · Pipelined ingest: scheduling, buffers and execution efficiency

**Source:** `research/next` 9fae41d3 (DF59 close); incumbent engine = DF59 final (`zeros3.go` dbfb305b…, measured at 1c40934a). **Final engine:** `zeros3.go` sha256 d24a489d…. CDC, digests, chunk/object identities, ETags, checksums, sinks, publication order and durability barriers are unchanged.
Host: 4 vCPU Xeon @2.3 GHz (Granite Rapids, SHA-NI), KVM guest, Go 1.27.0. No PMU (DF59 checked); evidence is process CPU per op (`cpu-ns/op`, user+sys, all goroutines), wall, B/op, pprof. Reference: perf-book c880e39 (§2.6–2.7, §8.1, ch. 13 cache coherence and scaling).

## Cost map (raw/costmap-incumbent.txt)
Compute-only (CDC + chunk SHA + object SHA + MD5, discard sink). Serial: 404 MB/s with MD5, 747 MB/s without. The incumbent pipeline (object SHA, MD5 and two chunk-SHA goroutines per ingest; the request goroutine reads, cuts and writes) reached the MD5 lane's limit (820 MB/s) for +19% CPU (+37% without MD5). Profiles of the same work: MD5 +15%, SHA +17%, CDC +52%, memmove +120% of their serial seconds, scheduler ~1.4%; three busy co-runners did not slow the serial path (no clock effect). The overhead is cross-core movement of every batch to four consumers (ch. 13: producer-written lines read by other cores), not synchronization.

## Changes (zeros3.go section 4a, ingestStream dispatch)
- **Stage assignment (D60-F).** With MD5: one worker runs MD5 (the 1.19 ns/B critical lane); one worker computes each chunk's SHA-256 and feeds the object SHA-256 from the same cache-resident chunk (1.06 ns/B), using DF59's first-chunk identity. Three goroutines instead of five, two cross-core readers instead of four. Without MD5 the incumbent layout stays (fusing there made the lone worker critical: D60-N).
- **Known spans (D60-K).** The pipeline now consults `opt.known` on the request goroutine (multipart completion): verified chunks are neither re-hashed nor re-staged unless absent, as on the serial path.
- **Admission (D60-A, DF59 D59-P).** Pipeline from 2 MiB instead of 32 MiB, same slot rule (GOMAXPROCS/2); segment-route sizes keep precedence.
- **Lazy buffers (D60-L).** A pipeline takes pool buffers only when none of its own is free, up to six: a short or paused body holds only what it has filled.
- Cleanup: the MD5 channel and per-pipe consumer count are gone (every batch has two holders: stream worker and writer).

## Evidence (raw/ab-confirm-final.txt: incumbent vs candidate b59d2d8e = final without lazy buffers, which measured 0.90–1.04 against it; 3 interleaved rounds; A/A in raw/ab-fused-pipeline.txt ±2–13%)
| Lane | wall | CPU/op |
|---|---|---|
| Store 2 MiB novel / repeat, 1 client | **0.54 / 0.53** | 0.82 / 1.08 |
| Store 8 MiB novel / repeat, 1 client | **0.46 / 0.48** | 0.85 / 1.08 |
| Store 2 / 8 MiB, 2 clients | **0.54–0.66** | 0.90–1.04 |
| Store 1–32 MiB, 4 and 8 clients (saturated) | 0.97–1.05 | 0.99–1.05 |
| Store 32 MiB, 1 client (already pipelined) | 0.97–1.05 | 0.90–0.98 |
| Signed PUT 4 MiB novel / repeat (server side) | **0.48 / 0.52** | 0.89 / 1.10 |
| Multipart completion 64 MiB, 8 unchained parts | 0.92 | **0.71** |
- Fused pipeline alone (10 rounds, compute-only, raw/ab-fused-pipeline.txt): CPU 0.90/0.915/0.95 at 128/32/8 MiB with MD5, wall 0.98–1.01. Completion (5 rounds, raw/ab-complete-known.txt): CPU 0.78, disjoint ranges.
- Tradeoff: medium repeated content spends up to ~10% more CPU at low load in exchange for half the latency; at saturation slots run out and the cost disappears (raw/admission-screen.txt: an active-ingest rule added nothing; 1 MiB lost 3–5% on novel content at saturation). Memory (raw/memory-paused.txt, 16 ingests of 2/8 MiB paused at half body): eager buffers held +517 KiB/request over the incumbent (two admitted pipelines × 6 × 768 KiB); with lazy acquisition (D60-L) +131 KiB/request, and 2 MiB requests allocate 647 instead of 1031 KiB. After two collections in-use heap equals the incumbent's (pooled buffers live one GC longer).
- Small objects (code path unchanged): the 3-round run showed loose 4 KiB novel 1.50×; a focused 7-round rerun put every loose/segment 4–64 KiB lane at 0.94–1.07× against A/A 0.87–1.06× (raw/ab-small-lanes.txt): noise of fsync-bound lanes, no change claimed.

## Audit and book
MA275 (fusing SHA with MD5: negative) tested a different pairing; D60-F pairs object SHA with chunk SHA, below the MD5 lane (IDEAS D60-M). No other dot finding covers the pipeline; no Duet evidence. Book: §2.6–2.7 (interleaved A/B with A/A, focused reruns for ambiguous lanes), §8.1 (bytes moved per consumer), ch. 13 (coherence traffic from producer→consumer sharing; scaling at 1/2/4/8 clients; frequency effect ruled out by co-runner test).

## Qualification
Final engine (raw/qual-root.txt, raw/race.txt, raw/static.txt): validate.sh fast PASS; strict root-qualify PASS (2,131 pass, 252 skip; `TestDF60Memory` added to the env-gated skip policy); `-race` over the pipeline, ingest, direct-pack, multipart and DF58–60 tests PASS with no race; gofmt, vet, no new imports, standalone linux amd64/arm64 (darwin, windows, 386 fail identically on DF59), reproducible build, source/test maps, producer identity (sums unchanged, `rgProducerSource` regenerated), commit identity. New Q1 coverage: TestDF60PipelineKnownSpans (serial/pipelined parity of chunks, object SHA, MD5 on/off, staged set, known spans present/absent, 3 read fragmentations); TestDirectPackLife body-failure test now covers both routes. Existing P1A tests cover cancellation, sink failure, premature EOF, slow/erroring readers, panics and concurrency. No fuzz: the cut loop is unchanged (DF58 FuzzDF58Cut) and the new branch is covered by the differential test. Full authority lanes not rerun (no format, durability or authority change; DF59 ran them on the same tree minus these changes). TestP3_RepackCrashPointsWithPipelinedStaging failed once in attempt 1 with a pre-existing Go heap fault (IDEAS Q60-1).

## Reproduce
```
go test -c -o cand.test .   # incumbent: DF59 final + zeros3_df60_bench_test.go
testing-harnesses/deep-frontier/DF60/code/ab.sh inc.test cand.test 3 'DF60Store|DF60Complete|DF59(Ingest|Put)$' 1s
testing-harnesses/deep-frontier/DF60/code/ab.sh inc.test cand.test 10 'DF60Compute/(8|32|128)MiB/md5=true/c1/pipe' 2s
ZEROS3_INGEST_ABLATE=pipemin=32 ./cand.test -test.run '^$' -test.bench 'DF60Store'   # previous threshold
```
Bench regexes are split on `/` per level, including inside parentheses: use one alternation per level.
