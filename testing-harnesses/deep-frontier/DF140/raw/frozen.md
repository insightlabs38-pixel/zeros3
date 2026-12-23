# DF140 frozen plan (written before any held-out measurement; the held-out traces were built, not run)

Candidate: 4 KiB blocks, fanout 64, overlay bound 4096 rows, fold factor 2.
Why (raw/dev.jsonl, raw/scale-sweep.jsonl): on the four dev workloads fanouts 32 to 256 and overlay bounds 1024 to 16384 are
within noise of each other in CPU, settled bytes and read latency. On a fully mapped 8 GiB volume with 256 random writes per
commit fanout 64 costs 9.1 ms CPU and 0.58 MB of map per commit, 128 costs 11.6 ms and 0.94 MB, 256 12.5 ms and 1.58 MB. No
overlay (eager path copy, fanout 128) costs 16.0 ms and 1.74 MB, and 1.8 times the CPU at 16 writes per commit. 16 KiB and 64 KiB blocks
cost 3 and 7 times the CPU on SQLite pages and more settled bytes, and save nothing that matters on ext4.

Held-out: ho-go (ext4, 512 MiB, Go source 1.24.4 > 1.25.0 > 1.26.0, 20 generations), ho-sqlite (256 MiB, sympy 1.12 > 1.13.3
> 1.14.0 as rows, 40 generations of 40 file operations), ho-rand4k (256 random 4 KiB writes x 30), ho-entropy (same,
incompressible, x 20). Built with F46's builders from trees F46 did not use.
Arms, interleaved, one process each: candidate (3 rounds, and once more in round 1 as A/A); the F46 prototype as published
(4 KiB, 1 MiB pages, bound 32768 blocks), 64 KiB block objects with a snapshot per generation, 4 MiB block objects likewise (3 rounds);
qcow2 with internal snapshots and raw sparse copies (1 round, not settled).
Metrics: commit CPU and wall, allocated bytes at the end and after gc, compact and repack, cold and warm 4 KiB reads, RSS, and every
generation's SHA-256 against the builder's.
Claims to test:
- C1 (scale gate of F46): commit CPU at 64 GiB within 2 times that at 4 GiB for the same writes, sparse and fully mapped.
- C2: commit CPU below every block-object arm by at least 2 times and not above the F46 prototype by more than 15%.
- C3: settled bytes not above the best block-object arm or the prototype by more than 5%; cold read p95 below 1 ms.
- C4: every generation exact, `verify -deep` clean after settling.
A difference counts beyond max(10%, A/A spread).
