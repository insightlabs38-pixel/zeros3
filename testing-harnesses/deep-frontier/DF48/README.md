# DF48 · Incremental maintenance and reusable reachability

**Verdict: DF48_PARTIAL.** Scheduled maintenance passes no longer re-read and re-decode every manifest. Each
online mark keeps the verified closures of the manifests it found live. The next scheduled mark reuses them and
re-reads a rotating eighth. On a fresh holdout, scheduled-pass CPU fell to 0.55x (geomean) and allocation to
~0.55x, with identical reclaim decisions and an exact live set. The price is resident memory: +75 MiB at 100k
manifests, which failed the frozen heap rule (R6). The mark is still O(store): a truly incremental mark (D48-I1)
is not built. No format change. Engine `zeros3.go` `2c18b77d…` (h48 candidate `35e458c1…`); DF47 `470f6612…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md) · [DF45-48 handoff](HANDOFF.md)

## Phase A (`raw/phaseA`, DF47 engine)
- An online pass costs the same at 0%, 0.1%, 1% and 10% changed: 200k small objects ~1.3-1.4 s CPU, ~430 MiB.
- 46% of it re-reads and decodes every manifest, hashing each packed one three times. 16% is merge bookkeeping.
- The FB-03 dirty gate already skips idle scheduled ticks (DF43 said no gate existed). It had two blind inputs:
  a tier policy edit by another process, and a staging file too young to sweep. Both waited up to 24 h.

## Mechanism (DESIGN.md)
- **Mark memo:** a closure is a pure function of manifest bytes named by SHA-256. It is reused only by scheduled
  passes. Explicit passes, verify, repair and offline GC read everything. Any issue drops the memo; a prune forgets
  its versions. The memo lives in process memory and is never persisted. Budget 64 MiB.
- **Lean, exact analysis:** binary manifests are validated by the same function without building hex strings, and
  record-verified bytes are not re-hashed. Memo hits skip locator lookups.
- **Gate inputs:** a tier policy stamp joins the idle key, and the time a left staging file comes due wakes the gate.

## Confirmation (12-epoch runner trace; 3 fresh families; 3 reps; `raw/h48/rules.txt`)
| rule | h48 (`35e458c1`) | h48b (compact memo, rejected) |
|---|---|---|
| R1 exact (full-scan oracle every pass, reads by SHA-256, reopen, verify -deep) | PASS | PASS |
| R2 identical reclaim work per epoch | PASS | PASS |
| R3 scheduled CPU (geomean <= 0.85, each <= 0.95) | PASS 0.547 (mixed 0.49, small 0.58, versioned 0.57) | PASS 0.625 |
| R4 scheduled allocation (each <= 0.80) | PASS 0.54-0.57 | FAIL 0.79-0.89 |
| R5 explicit-pass CPU (each <= 1.10 or +50 ms) | PASS (1540 -> 1542 ms small) | FAIL (small +16%) |
| R6 max live heap (each <= 1.30 or +64 MiB) | FAIL small 169 -> 244 MiB | FAIL small 166 -> 239 |
| R7 quiet-epoch CPU (geomean <= 0.85) | PASS 0.489 | PASS 0.576 |
- Small (100k): scheduled CPU over 12 epochs went from 8.0 s to 4.7 s. Mixed: 1.13 s to 0.56 s.
- After h48, the memo's cost estimate was raised to the measured ~415 B per manifest, so the 64 MiB budget bounds
  what is kept. No h48 cell reaches the budget under either estimate.

## Correctness and qualification
QUAL_PLACEHOLDER

## Not solved (IDEAS.md)
- O(changes) mark (I1/I2): roots are still enumerated, and closures still merged and pack records walked, every
  pass. Authority and representation closures depend on mutable records. Also open: precise purge on prune (I3),
  smaller memo entries (I7), rotation tuning (I4). Successor not launched.
