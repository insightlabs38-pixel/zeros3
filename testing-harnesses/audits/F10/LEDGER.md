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
