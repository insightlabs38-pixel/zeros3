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
