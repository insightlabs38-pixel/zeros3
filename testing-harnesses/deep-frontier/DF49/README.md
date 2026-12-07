# DF49: incremental live graph and bounded maintenance

Verdict: **DF49_PARTIAL**. The adopted live graph passed every frozen h49 rule and both strict qualification lanes.
It is not EFFECTIVE because the authority-dependency half of the objective is unresolved: a store with authority
bodies or representation roots keeps the DF48 memo (D49-I1). The kept DF48 damage bound (1/8 of live manifests
re-read per mark) is also still O(N) and now dominates a low-change pass (D49-I3, an owner decision).

## Question
Can a low-change scheduled maintenance pass cost what changed (D48-I1/I2, D43-I5/I6) instead of what exists,
without widening the DF48 damage boundary or any DF38-DF48 safety contract?

## What was built (zeros3.go; DESIGN.md)
- Live graph (D49-D1): exact refcounts of manifests, chunks and manifest UUIDs across online marks, advanced from
  a namespace key log against the previous mark's immutable capture; closures read only when a manifest count
  crosses zero; transient roots per mark; any irregularity falls back to the full scan in the same pass.
- Kept proof work (D49-D2): journal and snapshots every mark, newly live/loose/transient chunks checked, one
  rotation slice (1/8) of live manifests re-read and audited against the counts, one slice of namespace pages.
- Incremental pack usage (D49-D3); explicit passes audit the graph against their full scan (D49-D4); snapshot
  deletion subtracts kept roots (D49-D5); 8-slot pack handle cache per maintenance worker (D49-D6).
- Admitted: stores without authority bodies, representation roots or a placement observer. Others keep DF48.

## Confirmation h49 (frozen at 967ae481 before any run; `raw/h49/rules.txt`): R1-R10 PASS
- 14-epoch runner trace (restart, snapshot publish/delete, multipart, bulk rewrite, explicit kicks), 3 fresh
  synthetic families x 3 reps, incumbent DF48 close; decisions identical, graph == from-scratch oracle after
  every candidate pass.
- Low-change scheduled CPU cand/base: tiny (150k) 0.335, history (24k) 0.413, media (10k) 0.704 (geomean 0.460);
  allocation 0.38-0.62; whole trace 0.60 / 0.54 / 0.91; explicit sums 0.99-1.07; max heap 344 vs 376 MiB (tiny).
- Heavy epochs: restart 0.94-1.11, snapshot delete 0.41-0.65, 35% rewrite 0.82-1.38.

## Scale (`raw/sweep`, dev, one run per arm)
- Scheduled no-op CPU graph vs memo: 100k 48 vs 315 ms; 200k 93 vs 811; 1M 0.62 vs 9.7-10.7 s. 1% change at 1M
  0.91 vs 9.9 s. Graph memory 157 MiB at 1M objects.
- Not better: a full rewrite (1M: 38.0 vs 32.0 s, heap peak 706 vs 368 MiB while the graph rebuilds); loose 8 KiB
  files (both arms stat every live loose chunk each pass: ~1.2 s at 100k either way).

## What remains O(N) per low-change pass
- The rotation slice (1/8 of live manifests read, 55-75% of a 200k no-op pass), loose-chunk stats, journal and
  snapshot reads. Changing those is an owner decision on the DF48 damage bound (D49-I3, D49-I6).

## Qualification (final engine sha256 125c8761..., test binary 2a9669e0; LEDGER for attempts)
- Fast PASS (20204b28; tests changed after it, root-qualify covers them). Strict root-qualify 2295 = 2047 pass
  + 248 policy skip (+9 DF49 tests, none removed); resume after one acknowledged load-sensitive TestP3_RealKillDuringMaintenance calibration (DF48 binary alike, `raw/p3`).
- Authority: hook 1938 + 237, native 109 + 11, G1 ledger PASS (314 tests, 36 invariants); resume after the
  acknowledged DF40-DF48 FB03 hook-only flake (DF48 binary 17/40, DF49 16/40, `raw/fb03`). The 9 DF49 tests run
  CDC-baseline under the hook (the graph is never admitted with authority bodies; ledger rule added).
- Targeted race 128 selected: 125 pass + 3 skip at the final source. Mutants 15/16 killed (M10 survives).
  Static PASS.
- No persistent format, no new parser (no fuzz target needed); the graph is in-process and lost on restart.

See LEDGER.md, METHOD.md, FROZEN.md, REPRODUCE.md, IDEAS.md, HANDOFF.md.
