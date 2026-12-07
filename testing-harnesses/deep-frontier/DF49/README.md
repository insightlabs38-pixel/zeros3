# DF49: incremental authority graph and bounded maintenance

Status: in progress (verdict at close).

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

## Confirmation h49 (frozen at 967ae481 before any run; `raw/h49/rules.txt`)
- 14-epoch runner trace (restart, snapshot publish/delete, multipart, bulk rewrite, explicit kicks), 3 fresh
  synthetic families x 3 reps, incumbent DF48 close. R1-R10 all PASS.
- Low-change scheduled CPU cand/base: tiny (150k) 0.335, history (24k) 0.413, media (10k) 0.704; geomean 0.460.
  Allocation 0.38-0.62. Whole trace (heavy included) 0.60 / 0.54 / 0.91. Max heap 344 vs 376 MiB (tiny).
- Quiet epochs 0.26-0.36 (tiny, history). Heavy: restart 0.94-1.11, snapshot delete 0.41-0.65, 35% rewrite
  0.82-1.38 (tiny pays re-reading the removed manifests). Explicit sums 0.99-1.07 (single epochs 0.80-1.34).
- Decisions identical every epoch; the candidate's graph equalled a from-scratch oracle after every pass.

See LEDGER.md (decisions, evidence), METHOD.md, FROZEN.md, REPRODUCE.md, IDEAS.md, HANDOFF.md.
