# DF45 ideas (stable IDs D45-I*)

| ID | Idea | Status | Evidence / opportunity | Next experiment |
|---|---|---|---|---|
| D45-I1 | Factor piece prices out of P: keep (piece SHA, length) and the layout in P, prices in a kind keyed by piece SHA-256 and the pricer's closure | OPEN | P's closure holds `packCompressor` through deltaOpt's price function, so DF44's coder change alone would move P (retrospective: DF43->DF44). Re-pricing needs the piece bytes, i.e. the envelope: store the envelope (bytes) or re-encode from cached ops | Measure P bytes with envelopes vs re-encode CPU; then a P' kind without prices |
| D45-I2 | Declared producer boundaries for F, K, L, N | OPEN | Their roots are the generate/keep orchestration (3,400-3,900 declarations, 15 unreviewed escapes); F20 values them at ~6% of the cache's CPU (F 10.3, L 6.3, N ~0 of ~520 CPU-s) | Move feature extraction and record layout into producer functions taking content bytes; review hash.Hash/io.Writer escapes |
| D45-I3 | Narrow D/E: the shortlist closure includes the matcher defaults (`dwDcoreDefaultParams`), so a matcher change moves D/E as well as P | OPEN | D/E F20 value is negative (-5.5, -13.2 CPU-s): caching them may not pay at all | Ablate D/E caching on the DF45 timeline |
| D45-I4 | Previous-generation rollback window (F20-I004) under the ordinary budget | OPEN | Rollback after a real producer change is cold in every lane (epoch 11) | Spare entries used by the previous complete pass for one more pass; DF28 F10-001 contract must be revisited |
| D45-I5 | Runtime self-check of the table: embed the source (`go:embed zeros3.go`, +4.6 MB binary) and verify listed declarations' token hashes once per executable (parse 0.12 s, cached per exe) | OPEN | Closes the gap of a binary built from an untested modified tree with `-buildvcs=false` | Prototype; measure binary size and first-pass cost |
| D45-I6 | Value admission with per-entry regeneration cost (GreedyDual-Size, F20-I009) instead of kind rank | OPEN | Kind rank needs no frame change; GDS needs the cost in the frame | Only if the rank rule loses on a workload whose kinds' values invert |
| D45-I7 | Deletion-boundary purge (F20-I014) | OPEN | Entries of deleted content still live until the next complete pass (unchanged by DF45); kind-prefixed names do not yet carry content identity | Needs a content -> entry index |
| D45-I8 | Policy normalization beyond zero values | DONE (zero fields, default switches) | F20-I022: the two key-changing X1 upgrades appended default-false switches | - |

## Successor handoff
- DF46 (compression analysis, cold packing): reuse the DF45 convention. Cache results under a producer digest
  generated from the closure of the code that computes them (`df45ProducerSums`, declared boundaries,
  reviewed escapes) plus `rgBuildIdent`, and budget them through the kind-ranked plan cache. A new encoder
  version is a new closure: never share results with its predecessor by assertion.
- DF47 (repack): content/codec-stable vs location-dependent. P (envelopes, pieces, layouts by content) and
  D/E (shortlists) are content-keyed and survive relocation. Component prices inside P and the store state that
  `deltaShell`/`comp` re-read are location-dependent: they are recomputed on every use (re-read) or bound by P's
  closure (pricer). F entries carry chunk prices that a repack invalidates (F20-005; read-time check).
- DF48 (reusable facts, purge, pressure): nothing derived from deleted content is retained beyond the next
  complete pass (unchanged); under pressure the space gate trims the cache before refusing payloads (DF28),
  and value admission decides what is kept within the budget. What cannot survive a generation change:
  any kind whose closure the change touches, every F/K/L/N entry on a new executable, and prices on a
  pricer change.
- Unanswered from F20/F21: per-entry regeneration cost (I009), rollback window (I004), deletion-boundary purge
  (I014), multi-line base reservoir (F21, negative).
