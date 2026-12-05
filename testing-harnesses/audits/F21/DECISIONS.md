# Decisions

## Decision table
| Mechanism | Actual benefit | Complete costs | Conditions | Evidence | Alternatives | Disposition |
|---|---|---|---|---|---|---|
| Reservoir of pruned natural bases (the F20 lead) | Arrivals 34% cheaper than with the best live base (11.3 MB of 33.4 MB; 3.8% of changed bytes) | Holding the bases: 32.9 MB given what is live, before any hold time; store larger after the arrival in 96 of 96; +447 CPU-s optimize (+0.124 h) | Package-level keep-last-2, five multi-line npm packages, one store and tier, default `mixed` pricing | Measured, frozen rule, every version read back exact (F21-001, F21-002, F21-004) | Best live base (what the engine does today); CDC only | REJECT under measured conditions |
| Any same-tier physical reservoir for byte savings | None possible beyond coder imperfection | As above, plus closure and purge obligations once a held base is used | One store, one price per byte | Bound (RETENTION_MODEL.md) plus 96/96 engine arrivals and the LZMA cross-check (F21-003, F21-006) | Analytical artifacts (F20), better live coding | REJECT; reopen only under a changed assumption below |
| Holding pruned bases at a lower price than the arrivals (cold tier, already-paid protected copy) | Unmeasured; the only byte-time case the bound leaves open | Tier transfer, request costs, a second place for purge, promotion of the full closure before any live record may use it | A real price gap between tiers; a remote tier that is otherwise idle | Analytical only | Ordinary tiering of live data | HOLD (owner decision on any retention policy; needs a signed local endpoint lane) |
| Retention to avoid transfer or encode work | CPU went the wrong way (+447 CPU-s); transfer not measured | As above | Remote tiers, re-uploads of returning content | Measured for CPU only | Content-addressed dedup of what is still live | HOLD (untested for transfer) |
| Layout preservation without dead bytes (carry coded records through repack) | Not measured | Not measured | Maintenance-heavy stores | None in F21 | DF37 floors, LR24 operator profile | DEEPEN candidate (distinct question; the bound does not apply to work) |

## D1. Scope: step 1 only, then stop
F20's gate authorised step 1 only and named its stop rule. The rule's second clause fired; F21 builds no reservoir,
no admission policy, no holdout of other packages and no patch. The F21 prompt's sections B to E beyond that test are
excluded, not done (README, Exclusions).

## D2. Layout and members
Package-level keep-last-2 (the probe's rule) instead of per-key keep-N: it is what the 132-of-3,673 count measured,
and it needs four versions per arrival. typescript sampled to `lib/typescript.js` and `lib/tsc.js` to bound
downloads (about 46 MB unpacked per version); every other package uses every file.

## D3. Measure: store-level marginal bytes after full maintenance
Each lane plans from CDC on a fresh store and runs optimize, gc, repack and compact, so the measure is what the engine
keeps, whatever direction it codes in (DF17: the newest version stays CDC and older versions take the delta). Total
allocation (frozen) and payload only agree on every verdict.

## D4. The verdict reads clause 2, not clause 1
Clause 1 (S < 1%) did not fire: S = 3.80%. Clause 2 did, at every price ratio, and even with zero hold time
(B = -0.015 GiB-months if T_before = 0). This is the order the gate set: arrival headroom is necessary, not
sufficient.

## Gap to production
Nothing to integrate. No engine source changed; the only research code is a build-tagged applier/reader. A future
retention policy needs an explicit owner decision (deletion, retention and erasure semantics are unchanged).

## Ranked recommendation for DF46/47 (provisional names; the owner chooses)
1. **Analytical reuse, not physical (from F20):** output-based plan-cache identity with a golden CI check and
   value-ranked eviction (F20-I021/I022, F20 patch 4). Measured, small, no retention semantics touched. This is the
   case the prompt asks for where "preserving smaller analysis is superior": it keeps the expensive part of reuse
   (optimizer work) without holding any dead payload.
2. **Reuse-preserving maintenance without dead bytes:** carry existing coded records and contexts through repack
   instead of copy-through or re-encode, and pack by correlated lifetime (F21-I003). Saves work, so the bound does
   not rule it out; unmeasured, so DEEPEN before any design. Regime: maintenance-heavy stores with churn.
3. **Not recommended:** any optional reservoir of dead payload in the same tier (REJECT). A colder-tier or
   protected-copy variant stays HOLD until tier prices, transfer costs and an owner retention decision exist.

## Interactions, semantics and safety (for whichever of DF45-47 touches GC, repack or tiering)
- Deletion, retention and erasure semantics are unchanged by F21; any optional hold needs an explicit owner decision.
- Exact reachability stays the only delete gate; a hint may keep extra bytes, never widen what may be deleted.
- If an optional hold is ever built: admission only after the source is durable; no live record may reference it until
  its whole closure is promoted and protected; under ENOSPC optional bytes are reclaimed first; purge must cover the
  hold, its dictionaries, caches and remote copies; protected roots win over economic scores.
- Format and migration: none from F21.
- Validation for any successor: the three-lane marginal harness (`code/run_step1.py`) with full history read-back,
  plus the bound as the admission test (F21-003).
