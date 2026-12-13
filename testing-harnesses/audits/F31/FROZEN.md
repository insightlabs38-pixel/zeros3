# F31 frozen rules (committed before any scored run)

Engine: research/next 7359d680a (DF88_COMPLETE) plus `patches/f31-research-prototypes.diff`
(lab hook, bgGov, memGov; both prototypes off unless ZEROS3_F31_GOV=1 / ZEROS3_F31_MEM=1|2).
Pilots (`runs/pilot*`, `smoke*`, `tight*`, `heap*`, `prof*`) shaped the design and are not scored.

## Rig (one 4-vCPU guest, cgroup v1)
Server: `zeros3 serve` lab build in cgroups f31srv (cpuset 0-2; optional CFS quota and memory limit).
Load: `code/f31load` on cpu 3, open-loop Poisson, latency from the intended arrival (no coordinated
omission), at most 256 outstanding (excess counted as drops). Fresh copy of the 1.9 GiB fixture per run,
page cache dropped, 5 s warm-up discarded, 40 s scored load. Sampler 100 ms.

## Regimes and workloads
- R3-300, R3-600: 3 CPUs, no quota, no memory limit, 300 / 600 req/s (knee measured near 800).
- Q15-150: CFS quota 1.5 CPU, 150 req/s.
- MT-300: memory cgroup 400 MiB + GOMEMLIMIT 320 MiB, 300 req/s.
- Training mix W: get_range 40, get_small 25 (80% of reads on a 10% hot set), head 10, list 5,
  put_small 14, put_med 5, ingest 0.1 (48 MiB mean). Seeds 1, 2, 3.
- HELD-OUT mix H (run only after the training verdicts below are written): get_range 20, get_small 45,
  head 10, list 10, put_small 10, put_med 4, ingest 1 (32 MiB mean), bursts `10,0.3,2.5`, seeds 101-103.
Backgrounds: none; maint (`-maintenance all`, pass kicked every 1 s); opt (`-maintenance optimize`,
settle 2 s, kicked every 2 s); verifydeep (one `Verify(deep)` started with the load).

## Arms
INC (incumbent); GOV (bgGov); MEM2 (memGov, pressure mode); COUP (GOV + MEM2);
incumbent knobs KW1 (`-maintenance-workers 1`), KAD (`-background-yield adaptive`),
KDU (`-maintenance-duty-percent 50`) on maint and opt only (verify ignores them).
A/A: INC maint R3-600 seeds 1-3 run twice.

## Metrics
Foreground: read p99 (get_range, get_small, head, list) from intended time, p50, all-class p99, drops.
For verifydeep the read latency is also taken over the verify window only (`read_during_bg`).
Background progress: maint reclaimed MiB/s in the window; opt first slice seconds (256 MiB work);
verifydeep completion seconds (censored at 40 s). Resources: CPU-s, useful MiB per CPU-s, GC CPU,
peak RSS / Go memory / live heap, PSI, throttled time, store bytes and byte-time.

## Decisions (medians over seeds; ratio = arm / INC in the same cell)
- GOV is an adoption candidate if read-p99 ratio <= 0.85 in at least 4 of its 6 training cells
  (bg maint, opt, verifydeep x R3-600, Q15-150), no cell above 1.10, and progress ratio >= 0.6 in
  every cell (opt and verify: INC time / arm time).
  Held-out confirmation (H, R3-600 and Q15-150, verifydeep and opt): read-p99 ratio <= 0.95 and
  progress ratio >= 0.5 in at least 3 of 4 cells.
- MEM2 is an adoption candidate if on MT-300 opt the live-heap peak ratio <= 0.80, read-p99 ratio
  <= 1.10 and opt slice time ratio <= 1.25; and on R3-300 (no limit) read p99 ratio <= 1.10.
  Held-out: H on MT-300 opt with the same three bounds.
- A knob or arm that wins one cell but loses by > 10% in another is reported as a trade-off, not a win.
- A/A: if the A/A read-p99 spread exceeds 25%, ratios inside that spread are reported as no difference.
- Any failure, error or deadlock in a run voids that arm until explained.
