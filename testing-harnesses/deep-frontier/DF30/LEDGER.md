# DF30 ledger

Run token `0eb369472170de88fc5dc08bb44ecb87` (claim `ef7e90c`, base `89cf2f4` = DF29 close; `f0710e0` is
an empty-token claim superseded by `ef7e90c`). Host: 4 vCPU, 15 GiB, Go 1.27.0 linux/amd64, ext4 overlay.

## Reconciliation (checkpoint 1)

- Predecessors: DF23-DF29 all explicitly closed on research/next (DF29_EFFECTIVE, tested c30620a).
- Audit ref `audit/df-f7-f14` at `baf3665` (F15 close: LIMITED). Relevant: F9-005 (windowed deltas lack
  residuals and LZRC: 2.12x XD bytes on yq pairs, cold 9.18 vs 6.38 MB), F9-006 (canonical .tgz analysis
  redone every pass; MEDIUM), F9-011 (copy-address coding, measure first), F9-012 DISPROVEN (base choice
  is not the yq gap). F12/F13/F14 items are lifecycle/remote/cost and not DF30 dependencies.
- Already done, reused: DF25 residual copies (in-memory XD v3), DF29 LZRC frames (XD v4, publish-time
  recode priced at the profile's read rates), DF24/DF28 plan cache.
- Ranked headroom: (1) windowed records (>32 MiB) carry neither residuals nor LZRC nor shift-coded copies:
  ZW2 programs are tag/absolute-offset streams, DEFLATE per 128 KiB segment. (2) canonical .tgz (F9-006).
  (3) approximate seeds beyond exact anchors (yq gap to xz).
- Measured before choosing: on yq pairs the windowed matcher at default anchor density finds the same copies
  at 1 KiB, 256 B and 64 B anchor spacing (10 MB base is at the 256 Ki anchor floor), so matching density is
  not the windowed gap; the program representation is ([raw/panel-yq.jsonl](raw/panel-yq.jsonl)).

## Decisions

1. ZW3 = ZW2 whose segments are XD frame programs over the one base (shift, split, residual, DEFLATE;
   LZRC at publish under DF29's rule). Reuses xdFramePayload, xdResidProgram (now reading base bytes through
   an accessor: windowed segments read only the bytes next to each literal) and xdDecodeFrameWith.
   Fenced by store feature `zw3`; ablation `noWindowCoding` (bound into the plan-cache key) writes ZW2.
2. Panel anchors: the default planner uses 8-byte anchors (B7), not authWParams' 1 KiB; panel rows use 8.
   At 8 B, ZW3 residuals gave kubectl −32%, yq −23/−46%, SQLite −2..−5% ([pre-demote](raw/panel-a8-predemote.jsonl)).
3. Dense anchors find short off-diagonal copies inside regions changed in place, which stop residual
   extension (kubectl ZW3r was 4.32 MB at 1 KiB anchors, 5.19 MB at 8 B). Candidate: demote copies shorter
   than L that leave the previous diagonal; keep the smaller coded program. Sweep L = 16/32/64/128 on
   dev ([sweep](raw/panel-demote-sweep.jsonl)): 16 changes nothing; 64 is best or within 1% everywhere.
   Frozen: L = 64, one extra candidate per frame, in xdFramePayload (in-memory XD frames and ZW3 segments).
4. Dev families (opened): yq ×4 (F9 reference), kubectl 1.31.0-3 (56 MB, fetched dl.k8s.io), caniuse SQLite
   (DF25 regenerated, 40-44 MB). Fresh held-out families are still needed for confirmation.
5. Tests whose subject is DF16 primed frames pin noResidual (as DF29 pinned noLZRCFrames there): demoted
   residual frames now outcode primed frames on those fixtures.

## Resumption (run token `3d9135e0d3d65e76455574528d33c96e`, claim `e977b6e`)

The first run's lease (`0eb36947`, last marker `2fc2942`, lease to 16:01Z) had expired for six hours with no
pause marker; this run claimed on top of it and kept every pushed checkpoint. Focused DF25/DF29/DF30 and
plan-cache suites passed at `2fc2942` before any change. Fixtures rebuilt from the published sources: DF20,
yq, BusyBox (now reachable) verify against DF25's `panel.sha256`; the SQLite fixtures are regenerated and do not
match DF25's hashes (host SQLite version), as in the first run. Audit ref at `ba74536` (F16 claim only; F15
closed LIMITED with cold-dictionary patch candidates, no CRITICAL/HIGH, outside DF30's delta scope: deferred).

7. Rules 1-5 holdout (frozen engine `2fc2942`): see README. Confirmed without retuning.
8. Approximate nomination screen (B): after exact seeds and residual extension, word-difference and spaced
   seeds nominate the remaining literal runs; the spaced seed won on every dev pair. Engine: near seeds
   (rule 6). The screen's kubectl gain (-10% of an in-memory record) used the sparse in-memory matcher as
   baseline; the engine encodes kubectl as a windowed record with dense 8-byte anchors, where it realizes far
   less: the dev lanes show the realized effect, the probe only the screen.
9. Canonical streams (D): F9-006's cache (first run) plus negative verdicts cached; admission economics
   measured with a canonical lane (opt-in) rather than enabled by default: CLI defaults (`AllowRep`) already
   build gzip group representations in `repOpts`, so a profile default would analyze containers twice.
10. Rule 6 (near seeds) frozen with an adoption criterion before its holdout; the holdout met it; the signed
    windowed panel afterwards showed a read regression on terraform (whole 210 → 974 ms). Removed from the
    engine at `d857743`; receipts reproduce at `6d6a599` (engine with near seeds and all harnesses as run).
11. Canonical admission economics measured with an opt-in lane (`can-archive`); not made a default (README).
12. Engine frozen at `d857743` (zeros3.go sha256 `9c4efa46…`): rules 1-5 as frozen plus cached canonical
    rejections. Qualification receipts: [qualification.txt](raw/qualification.txt).

## Completion state

Milestones A-E done for this batch: A (reconciliation, first run), B (screen, engine prototype, removed),
C (ZW3, demotion, LZRC segments, signed reads), D (analysis cache incl. rejections; admission measured,
not adopted), E (dev and frozen holdout lanes, signed panel, qualification). Open items are the README's
handoffs; nothing is left mid-way.
