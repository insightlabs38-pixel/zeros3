# DF67 · Small-object segments

**Baseline:** `research/next` 097a411a (DF65_DF66_INTEGRATED), engine `zeros3.go` 971ed414…. **Final engine:** `zeros3.go` a7a48485….
No format, record, index, identity, durability barrier, ordering, visibility or error-contract change.
Host: 4 vCPU Firecracker guest, ext4 on virtio, Go 1.27.0; no PMU (DF58/59 check). Evidence: wall, process CPU (rusage,
all goroutines), allocation, held/retained heap, fsync counts, batch occupancy, pprof CPU/alloc profiles. perf-book c880e39.

## Cost map (baseline, code/zeros3_df67_bench_test.go: ingestStream + commitIngested, as handlePutObject after SigV4)
- Disk: a small PUT is fsync-bound (segment + journal; 0.46 fsync/op at c=16), group commit fills 5–20 requests per segment batch.
- Leader path: after the segment fsync the leader fed every batch byte into a running SHA-256 (the future pack id). At 256 KiB–1 MiB
  objects that was 20–25% of batch latency for every member (tmpfs probe without it: wall −20% at c=4).
- Write buffer: the pool dropped a smaller buffer and allocated an exact one per larger batch: 290 KB/op at 1 MiB c=16.
- Per request: request struct + two channels, a batch slice and queue copy, a sink map and record slice, an in-batch map.
- Open: recovery re-hashed the adopted segment twice (record digest and running digest), plus a map insert per record and a
  copy through a section reader: 74 ms for a 26 MB / 40k-record segment. Read-only openers (stats, verify, doctor) paid the same.
- Remaining, not segment-owned: locator publication per batch (~10% CPU, ~20% of bytes, tmpfs 1 KiB c=16; IDEAS D67-L);
  loose-path stat per new chunk (~5% tmpfs, D67-C); digests and journal (other owners). Seal: two hashes per byte (body + proof).

## Changes (section 4d, `verifyPackExact`)
- **Seal-time body proof** (`segBodyProof`): no writer-side running digest. The seal reads the durable body once, proves header,
  tiling, every record header and payload digest, and takes the body digest from those bytes; then index and footer are written,
  fsynced and proved (`verifyPackStaged` without records). Damaged bytes are refused before any tail is written (D57-O/D59-R
  resolved without a watermark format change). Same two hashes per byte overall, moved off the commit path.
- **Recovery scan**: in-place parsing from 512 KiB reads; repeated digests via `packDigestSet` with the exact map fallback (same cut).
- **Commit path**: one result channel per request (leadership handed by sentinel), leader-owned batch storage and in-batch set,
  entries staged in segment spare capacity, sink digest set only past 16 records, two embedded sink records.
- **Leader write buffer** kept while writers queue, pooled when idle, grown geometrically; same 16 MiB retention bound.
- D61-T: the seal-hook test reports with Errorf, so a failure fails instead of hanging Close.

## Results (final vs baseline, 5 interleaved rounds with A/A; raw/final-*-summary.txt)
| disk, novel | 1 KiB | 4 KiB | 64 KiB | 256 KiB | 1000 KiB | A/A |
|---|---|---|---|---|---|---|
| wall c=1 / c=16 | 1.03 / 0.93 | 1.03 / 0.97 | 0.87 / 0.82 | 0.85 / 0.75 | 0.88 / 0.76 | 0.95–1.08 |
| CPU c=1 / c=16 | 1.04 / 0.91 | 0.97 / 1.00 | 0.91 / 0.91 | 0.96 / 0.92 | 1.00 / 0.97 | 0.96–1.06 |
| allocs, B/op c=16 | 0.87, 0.86 | 0.86, 0.87 | 0.88, 0.73 | 0.91, 0.63 | 0.93, 0.41 | ~1.00 |
- p99 c=16: 0.64 (64 KiB), 0.84 (256 KiB), 0.88 (1000 KiB). Repeat/edit lanes: allocs −9 to −13%, wall/CPU 0.86–1.01 (a 4 KiB
  edit outlier, 1.11, was 0.93 on an 8-round rerun). tmpfs (engine only): wall 0.65–0.86 at ≥64 KiB, CPU 0.89–1.02.
- Open 2,000 / 20,000 objects: wall 0.69 / 0.69, CPU 0.68 / 0.73; segment scan alone (read-only openers) 0.55 / 0.70.
- Seal of an adopted 26 MB segment: 21 → 36 ms (CPU 31 → 49): it now carries the digest open used to compute; open+seal
  95 → 87 ms wall, 110 → 106 ms CPU. Wider proof pipelines (4 buffers, 3 helpers) gave no wall gain, +15% CPU: rejected.
- Held heap per paused request (DF59 probe, 256): 64/768 KiB unchanged; 4 KiB +0.4 KiB (embedded sink records). 768 KiB novel
  allocation −29%; retained after two GCs unchanged or lower. fsync count and batch occupancy unchanged.

## Qualification (raw/)
- Focused (final binary): segment, seal, P1C (incl. crash), DF37/56/59/61/67, FB03, B4, P3, Rep*, producer and pre-feature
  binary tests, 531 top-level tests: PASS (raw/final-focused.txt). New: TestDF67SealProvesDurableBody (payload, record header, segment header, last
  record; formats 1/2; mutant without record checks killed), TestDF67AdoptedSegmentSeals (multi-run segments; digest mutant
  killed), TestDF67ScanDifferential (400 mutated segments vs the incumbent scan; dup-check mutant killed).
- `-race`, 158 tests (same regex, Q60-1 test skipped): PASS, no race (raw/race-targeted.txt; binary at d21a58e, engine
  differing from final by comments and generated constants only).
- Pre-existing failures, same-batch base vs candidate (raw/q60-flakes.txt, raw/fb03-b4-flakes.txt): Q60-1 heap fault
  15/48 vs 14/54; FB03 (authority hook) 63/200 vs 81/200 overall, 42/120 vs 47/120 after the first batch and 15/40 vs
  15/40 with launch order swapped (same maintenance-carry signature; no semantic change on that path); B4 0/40 vs 0/40.
- Static (raw/static.txt): gofmt, vet, standalone linux amd64/arm64, no requirements or new imports, source/test maps,
  producer sums unchanged (`rgProducerSource` regenerated), commit identity. Not run (per protocol): root-qualify, authority.

## Audit and book
dot: MA7-002 adopted (equivalent form), MA7-003 superseded by the leader buffer, MA7-004 not repeated. F22-002/009/010/013
read (presize not pursued: D67-F). D57-O, D59-R, D61-T closed. No audit branch merged. perf-book §9.1 (on the critical path
latency counts, elsewhere throughput: the digest left the serialized leader path), §8.3 (temporary allocations, reuse,
hidden zeroing of fresh batch buffers), §13.2 (Amdahl: the leader's serial section bounds group-commit scaling).

## Reproduce
`go test -c -o cand.test .` (baseline: 097a411a + zeros3_df67_bench_test.go); `code/ab.sh 5 '1,4,64,256,1000:novel:1,16' base.test
base2.test cand.test > out; code/summ.py out base.test`; `DF67_OPEN=2000,20000 ./cand.test -test.run TestDF67Open -test.v`;
flakes: `code/flake.sh`, `code/flake-pair.sh` with race binaries (`ZEROS3_G1_RETIRE_ALL=1` for FB03/B4, `GOGC=5` for Q60-1).
