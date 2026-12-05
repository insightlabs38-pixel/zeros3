# F20-F21 combined handoff (compact)

F20 (closed COMPLETE at 3430fd26) asked how long analytical work stays useful; F21 asked whether keeping dead
physical content pays. Neither edits the other's records; paths are relative to `testing-harnesses/audits/`.

## What to act on
1. **Plan-cache identity, not physical retention.** Across 15 real upgrades DF24-DF39, 0 of 20,726 same-key cached
   analyses changed at 13, yet executable identity discards all of them (F20-004). Lead: output-based identity with a
   golden CI check (F20-I021, F20-I022); reproducible flags keep rebuilds warm today (F20-002).
2. **Value-ranked plan-cache eviction** passed its frozen test (F20 patch 4, `F20/patches/`, DECISIONS row DEEPEN).
3. **No reservoir of dead bytes for byte savings.** In one store at one price per byte, holding a pruned base costs
   at least what it saves (`F21/RETENTION_MODEL.md`); measured on 96 maintenance-line arrivals, the store with the
   base was larger after the arrival in every one (F21-001..F21-003).
4. **Owner decision still open:** F8-002 HIGH, a restored store copy reads acknowledged objects as missing
   (F19-H01, F20-H07, F21-H03).

## Useful code
- `F20/code/run_lane.py`, `make_trace_f20.py`, `zeros3_f20_apply_test.go`: chronological lane replay with per-step CPU,
  plan digests and allocation.
- `F20/code/pcident/`, `gen_ident.sh`, `retro_*`: plan-cache identity across releases.
- `F21/code/run_step1.py`, `zeros3_f21_test.go`: three-lane marginal-bytes harness with full history read-back;
  resumable; takes optimizer flags.
- `F21/code/lzma_bound.py`: independent conditional-size cross-check.

## Remaining experiments, ranked
1. Carry coded records through repack instead of re-encoding (F21-I003): saves work, so the bound does not apply.
2. Output-based plan-cache identity in CI (F20-I021/I022).
3. Cold-tier or protected-copy bases (F21-I001, F21-I004): the only byte-time cases the bound leaves open; need
   tier prices, a signed local endpoint and an owner decision on retention.
4. Transfer avoidance for returning remote uploads (F21-I002).
