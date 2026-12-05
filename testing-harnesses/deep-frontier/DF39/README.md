# DF39 · Native engine convergence, authority qualification and integrated efficiency

**Verdict: DF39_PARTIAL.** The authority (retire-everything) qualification now measures the engine rather than
its harness, and it found two real engine defects, both fixed:
- Online maintenance could leave a body record that can never be served. Deep verify then reported permanent damage.
- A failed body read lost its cause behind a missing-chunk error.

DF38's P1B claim leak is fixed. The optimizer runs 0.83x faster on a frozen holdout with byte-identical output.
Peak memory rose up to 1.15x, which fails one of six frozen rules. That failure, and the optional DF38 cuts not
done, make this PARTIAL. No known authority correctness defect remains.
Engine `zeros3.go` sha256 `4c796ba7…`.
[Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) · [Reproduce](REPRODUCE.md) ·
[Audit dispositions](AUDIT_DISPOSITIONS.tsv)

## Engine changes (standard library only; no format, journal or authority-contract change)
1. **Broken revived bodies** (`maintDropBrokenRevived`, report field `broken_revived`). A PUT can reuse content whose
   orphan body record lost its packed pieces in the pass's swap. The late pin revives the record but not its
   pieces, so the pass now removes such records to a fixpoint.
2. **Deferred chunk publication is joined on every `publish()` exit**, panics included (P1B claim leak).
3. **Fallback reads keep the body's error** (`authCauseReader`): for example "missing remote credentials" instead
   of only "chunk file does not exist".
4. **FB08:** the wire-codec time budget is a pure, tested function; a single preempted probe is re-measured once.
5. **Optimizer:** batched anchor insertion (the same index table) and reuse of planning's single-base indexes when
   encoding.

## Qualification harness
- **G1 hook:** retires only chunks that production reachability no longer needs, and only for servable bodies.
  An independent oracle checks it, with mutation kills.
- **t1run v4:** child output quoted by a test is no longer taken as a result. That caused 46 false failures.
- **Lanes:** `validate.sh authority` runs both lanes strict with separate receipts.
- **Residual:** every remaining hook-lane failure is classified per test, each with a stated reason (new class
  `cdcbaseline`), and its invariant is declared by a passing test.

## Results
| check | DF38 | DF39 |
|---|---|---|
| authority lane (retire-everything), strict | 178 fail of 2089 | PASS 2096: 1860 pass, 236 policy skip; native 120 PASS |
| root-qualify (strict, normal) | PASS | PASS 2216: 1969 pass, 247 policy skip (twice) |
| optimize phase, holdout geomean | 1.00 | 0.832x (worst 0.855x), outcome identical |
| integrated wall, holdout geomean | 1.00 | 0.866x |
| peak RSS, holdout worst | 1.00 | 1.147x (R5 FAIL) |

## Audits
Dot is still active (MA40); its 302 findings include no CRITICAL. All of them are held by owner direction
([pointer](../DOT_BACKLOG.md)). The Duet F8-001 and F14-001 gates hold.

## Not done
The optional DF38 subprocess/ENOSPC lanes, a `storeRepSource` virtual fallback and a memory-neutral index cache are
in [IDEAS](IDEAS.md) as handoffs DF40–DF44 may take. None is authorized here.
