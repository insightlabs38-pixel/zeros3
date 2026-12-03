# F10 resource ledger

Source `a477f50`, Go 1.27.0, 4 vCPU / ext4. Lanes: typescript-js + mime-json (DF20 dev, authentic), 72.98 MB logical ingested over 12 arrival epochs + 2 quiet epochs, then retention (2 versions) and one more unchanged pass. Allocation is `st_blocks*512` per top-level directory; writes are `/proc/self/io` `write_bytes − cancelled_write_bytes` (device writes the process dirtied, caches included). Rows: `raw/lanes/*.jsonl.gz`; tables: `raw/lanes/summary.txt`.

## Lifecycle lanes

| lane | budget MiB | optimize CPU s | net write amp | cache writes MB | end alloc MB (auth + cache) | cache unused by last pass | peak alloc MB | peak RSS MiB |
|---|---|---:|---:|---:|---|---|---:|---:|
| retain | 256 | 58.1 | 1.529 | 27.61 | 28.67 (2.02 + 26.66) | 25.06 MB (97%) | 38.26 | 711 |
| retain-off | off | 264.4 | 1.131 | 0 | 2.02 (2.02 + 0) | – | 13.23 | 847 |
| churn | 256 | 31.5 | 1.477 | 18.94 | 20.41 (2.04 + 18.37) | 16.95 MB (95%) | 29.67 | 522 |
| churn-off | off | 51.2 | 1.216 | 0 | 2.04 (2.04 + 0) | – | 12.92 | 578 |
| churn-b24 | 24 | 31.2 | 1.476 | 18.94 | 20.41 (2.04 + 18.37) | 16.95 MB (95%) | 29.67 | 516 |
| churn-b8 | 8 | 42.0 | 1.329 | 8.85 | 10.59 (2.04 + 8.55) | 8.39 MB (100%) | 21.24 | 518 |
| churn-b8 + F10-001 | 8 | 34.5 | 1.333 | 14.64 | 10.35 (2.04 + 8.31) | 6.99 MB (89%) | 19.68 | 500 |
| churn + F10-001 | 256 | 30.8 | 1.472 | 18.94 | 20.41 (2.04 + 18.37) | 16.95 MB (95%) | 29.67 | 517 |

`retain` keeps every version until the end (DF20/DF24 shape). `churn` prunes to 2 versions and runs online maintenance every epoch, simulates an executable upgrade before epoch 6 and reopens the store after epoch 9. The authoritative store is the same with and without the cache (plans are identical by DF24's construction; pack allocation matched within 0.02 MB here).

**DF24 reconciliation.** `retain` vs `retain-off` reproduces DF24's dev shape on two of its seven families: optimize CPU 0.22× (DF24 0.21×), write amplification 1.13 → 1.53 (DF24 1.10 → 1.34), cache 26.7 MB against a 2.0 MB store (DF24 38 MB against 6.3 MB). DF24's lanes prune once at the end and never change the executable, so they did not show that 95–97% of the cache is unused after retention (F10-006), nor the 8 MiB lock-up after an upgrade (F10-001).

## Unit economics of the plan cache (measured, not priced)

| lane | optimize CPU saved vs off | extra net device writes vs off (whole run) | CPU-s saved per MB written | disk held at end (× authoritative) |
|---|---:|---:|---:|---:|
| retain | 206.3 s | 29.0 MB | 7.1 | 26.7 MB (13.2×) |
| churn | 19.7 s | 19.1 MB | 1.0 | 18.4 MB (9.0×) |
| churn-b8 | 9.2 s | 8.2 MB | 1.1 | 8.6 MB (4.2×), 100% unused after the upgrade |
| churn-b8 + F10-001 | 16.7 s | 8.5 MB | 2.0 | 8.3 MB (4.1×) |

Break-even (stated assumption: an operator prices one CPU-second against one MB of device writes plus the MB held on disk): the cache clearly pays where many unchanged passes revisit retained history (`retain`: 7 CPU-s per MB written, unchanged pass 0.5 s instead of 24.4 s). It roughly breaks even under per-epoch retention (`churn`: 1 CPU-s per MB) and holds 9× the store on disk, almost all dead. It does not pay at all in `churn-b8` after an upgrade (0 hits, cache-off CPU, 8.4 MB held) unless F10-001 is applied. Real cloud CPU and storage prices were not used (no paid infrastructure).

## Plan-cache allocation vs budget (F10-004)

Authentic lanes: entries average ~100 KB, allocation 1.02–1.03× logical. Generated 192 KiB contents: 1923 entries averaging 4 KB, 13.94 MB allocated for 7.62 MB logical (1.83×). The budget counts logical bytes only.

## Disk pressure (F10-002)

128 MiB tmpfs, floor 4.19 MB: plan cache 13.94 MB (two thirds from earlier executables); a 2 MiB signed PUT gets 507 at floor + 1 MiB; unchanged and upgrade passes give back nothing; deleting `plan-cache/` alone frees 11.8 MB and the PUT is admitted. The F10-002 mitigation gives back 3.1 MB at the next pass (to twice the floor) and the PUT is admitted.

## Remote disk cache (F10-003; no remote contacted)

16 KiB pages in 16,392-byte slots. Contiguous pages: 1.001× allocation. Any gap between cached pages: 1.25× (20 KiB per 16 KiB page), and accounting still counts 16,392 B per page. At a 4 MiB bound, scattered pages peaked at 5.20 MB (1.24×). After a reopen the cache counts real allocation, so the drift is within one process. Every cold page fetched is written once (≥1.0× of fetched bytes); a one-pass scan through more than the bound evicts whole objects least recently used and caches nothing it will reuse. Remote GET counts and refill are F8's evidence (E5, F8-004/005); not repeated.

## Memory (cgroup v1, retain lane)

The optimizer's reported heap peaks at 295 MiB; the process peaks at 711 MiB with default GC. In a 512 MiB memory cgroup without GOMEMLIMIT the lane is SIGKILLed after 22 s. With GOMEMLIMIT=448MiB in 512 MiB it passes (467 MiB RSS, same CPU); with GOMEMLIMIT=320MiB in 384 MiB it passes (389 MiB RSS, CPU +20%). The engine does not read cgroup limits; the `authority` CLI sets a 192 MiB soft limit by default (`-max-memory-mib`), below this optimizer heap (CLI path NOT RUN).

## Scaling (generated families; DF24's ladder shape, not authentic data)

DF24's `TestDF24Scale` on this host (`raw/scale_df24_ladder.jsonl`), CPU seconds per pass:

| families | contents | full pass | 3-change incremental | unchanged | unchanged ms per content |
|---:|---:|---:|---:|---:|---:|
| 64 | 193 | 5.38 | 0.28 | 0.16 | 0.85 |
| 256 | 769 | 21.95 | 0.85 | 0.77 | 1.00 |
| 1024 | 3,073 | 106.76 | 4.04 | 3.99 | 1.30 |

Encodes (21) and work bytes (4.4 MB) of the incremental pass stay constant, as DF24 claims; its CPU follows the store (about n^1.15) and at 3,073 contents equals an unchanged pass. CPU profile of the unchanged pass (`raw/profile/`, 3,072 contents, 4.4 CPU-s): candidate generation 4.01 s, search 0.13 s. Inside `rgGraph.generate`: `rsIndex.rank` 39% (postings binary searches), `newRSIndex` 26% (sorting all postings), plan-cache reads 11%. `solve()` skips settled partitions, but only after every region's candidates were ranked (F10-007). At 768 contents the same split is 0.81 of 0.91 CPU-s.

Repeated executable upgrades at the default 256 MiB budget, 1,024 families (`raw/upgrades/unpatched.jsonl`, `TestF10Scale`, 2 unchanged passes after each upgrade). Each executable's entries are 64.5 MB in 17,509 files.

| after upgrade | pass 1 CPU s | pass 2 CPU s | written / refused entries (pass 1) | cache MB |
|---|---:|---:|---|---:|
| none (warm) | 3.7 | – | 0 / 0 | 64.5 |
| 1st, 2nd, 3rd | 106–114 | 3.6–4.0 | 17,509 / 0 | 129 → 258 |
| 4th | 109.3 | 110.2 | 2,622 / 14,887 | 268.4 |
| 5th | 119.0 | 112.9 | 0 / 17,509 | 268.4 |

With F10-001 (`raw/upgrades/patched.jsonl`, 3 passes per upgrade): upgrades 1–3 as above; after the 4th, pass 1 evicts 5,836 unused entries (214.5 MB), pass 2 writes the 14,887 refused entries (120.0 CPU-s) and pass 3 is warm (4.5 CPU-s); after the 5th, pass 1 evicts 17,506, pass 2 writes 17,484 and pass 3 is warm (4.2 CPU-s). The cache still holds about three earlier executables' entries at the budget (F10-006).

Every upgrade costs one cold pass by design (keys bind the executable hash). From the 4th upgrade the cache is full of earlier executables' entries, nothing is evicted, and every unchanged pass costs a cold pass (30× the warm 3.7 s). The process peaked at 1,508 MiB RSS (`raw/upgrades/receipts.jsonl`). Device writes per cold pass were 184–216 MB for 64.5 MB of new entries (everything the pass dirtied; 17,509 small files on ext4).
