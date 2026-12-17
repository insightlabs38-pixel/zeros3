# DF65 · Pack staging and durable publication

**Source:** `research/next` 3089901d (DF64 close); incumbent engine `zeros3.go` 72712a95…. **Candidate:** see STATE.md.
Host: 4 vCPU Xeon Firecracker guest, ext4, SHA-NI, no CPU PMU; Go 1.27.0. Benches: `zeros3_df65_bench_test.go`.

## Cost map (incumbent; raw/base-*-top.txt, raw/strace-1m.txt)
- **Publishing a pack is hash-bound.** `DF65Publish` (build, Finish, verify, publish) costs 2.3–2.7 ns of CPU per pack byte. At 64 MiB, SHA-256
  is 64% (body hash while writing plus the payload re-hash on readback, both contractual), syscalls 20%, memmove 5%.
- **Phases per pack** (`ZEROS3_DF65_PHASES=1`): 1 MiB add 0.28 / Finish 1.39 / verify 0.42 / publish 0.25 ms; 64 MiB 47 / 5.7 / 13.5 / 0.9 ms.
  Finish at 1 MiB is mostly the two fsyncs. A 1 MiB pack takes ~40 syscalls; removing a quarter of them saves < 1% (D65-S).
- **Whole PUT:** in a 1 MiB PUT, SHA is 38% and MD5 32%; the pack path is 10–20%.
- **Waste found:** a direct-pack stream whose last pack falls under the minimum (8 MiB for large objects) staged the tail into a pack file, then
  rewrote it loose at Flush: 1.03–1.09 bytes written per body byte for 66/70/134 MiB objects. The writer pre-filled 8 × 256 KiB buffers per pack, and
  each pack builder reserved 1024 entries even for a 1 MiB object.

## Changes (no format, wire, policy or verification change)
- **Tail route** (`packSink.tailLoose`): when the declared size proves the rest of the stream can only go loose, new chunks go straight to a
  CAS batch. Same placement as before: the policy test "pack below the minimum" still holds. 70 MiB object: wall 183/186 → 161 ms, CPU
  460/469 → 437 ms, written bytes per body byte 1.086 → 1.001. 66 and 134 MiB: 1.031/1.046 → 1.001, wall −3/−4%.
- **Verified-layout publish:** `publishCheckedPack` registers the layout that `verifyPackExact`/`verifyPackFile` just proved, instead of re-reading
  the renamed file (`loadPackFile`). `sameSealedPack` still checks the renamed file. The feature scans are one pass. 18–20 fewer allocations per pack.
- **Lazy writer buffers:** `packWriter` takes its buffers from the pool only when the writer falls behind (up to 8, as before).
- **Right-sized builder entries** from the declared remaining size. `TestDF60Memory` (n=32), heap held per novel request for 2 and 8 MiB objects:
  2565 → 1075 KiB (−58%). B/op of `DF65Large` drops 7–60% (raw/ab3-summary.txt, raw/ab3-mem.txt).
- **Neutral elsewhere:** publish CPU for 1–64 MiB packs and DF60Store PUT throughput (1/8/32 MiB, novel/repeat, c1/c4) stay within the A/A band
  (A vs A2 differ by up to ±3%). A repeat 1 MiB PUT allocates 3 more objects (the tail batch, about 0.4 KB).

## Q60-1 (`TestP3_RepackCrashPointsWithPipelinedStaging` heap fault; raw/q60/)
Faults in 4 of 6 runs at GOGC=5 on the incumbent. It still faults in every variant tried: no Green Tea GC, go1.27.3, no mmap, writer goroutines
joined on panic, serial staging, `-N -l`, asyncpreemptoff, GOMAXPROCS=1, gccheckmark (no violation found) and clobberfree. The race build
reports no race and also faults, once before any simulated crash. The zombie objects are ordinary engine allocations: an `os.PathError`, path
strings, a staging closure. 120 crash-free repack+verify cycles never faulted. Orphaned writer goroutines are not the cause, which refutes DF55's
hypothesis. Status: pre-existing, open, not caused by DF65 (D65-Q has next steps). The candidate shows the same rate (raw/q60-candidate.txt).

## Negative findings (IDEAS.md)
Overlapping verify with fsync, or verifying bytes while writing them, breaks the tested rule that a pack is verified after fsync (D65-V).
Comparing against retained buffers (memcmp) was rejected (D65-M), as was syscall trimming (D65-S, < 1%) and abandoning jobs on Abort (D65-A).
Large-tail policy (D65-T): a packed 6 MiB tail is about 35% faster than a loose one. This is a policy decision and is handed off.

## Book (perf-book c880e39)
§2.1/2.6: every claim is an alternating A/E/A2 run with an A/A copy. Discriminating probes came first (phases, strace, /proc/self/io), then
changes. §8.3: lazy buffers and right-sized entries cut memory held per request, not CPU. §13.2: the writer, hash and fsync goroutines already
overlap, and SHA bounds a single pack, so adding parallelism inside one pack has no headroom.

## Integration with DF66 (raw/integration/)
The combined engine 971ed414… is DF65 plus DF66 with only generated content regenerated. The combined panel keeps both sets of gains
without regression. `validate.sh fast`, 930 joint regression runs, targeted race and static all pass (STATE.md).

## Qualification and reproduction
See STATE.md and raw/qual-*.txt. `go test -run '^$' -bench 'DF65(Publish|Large|Abort)' .`; `ZEROS3_DF65_PHASES=1 go test -run TestDF65Phases -v .`;
`DF60_MEMORY=32 go test -run TestDF60Memory -v .`; Q60-1: `GOGC=5 go test -run TestP3_RepackCrashPointsWithPipelinedStaging -count=1 .` (raw/q60/run.sh).
