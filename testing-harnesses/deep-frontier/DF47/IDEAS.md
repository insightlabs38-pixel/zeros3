# DF47 ideas (stable IDs)

| ID | mechanism | measured opportunity (source) | constraint / risk | exact next experiment | owner |
|---|---|---|---|---|---|
| D47-I1 | Lifetime-aware context selection: train cold dictionaries and small-record contexts only on content likely to outlive the next prune (shared d-mers across >= 2 records, current versions over history-only records) so a kept context stays live-covered | dev churn: every kept cold context was refused after one epoch (49-2800 deleted-only bytes, runs to 364 B, LEDGER D47-D4); DF46's cold saving (synth 0.73x, gnet 0.87x with keep unchecked) is the ceiling | changes first-pass dictionaries (bytes); placement-time signals only, no future knowledge | COVER over records referenced by current versions, segment score counts only d-mers in >= 2 records; measure first-pass bytes and keep survival over 8 epochs | DF48 |
| D47-I2 | Context scrubbing for DEFLATE presets: zero the deleted-only bytes of a kept preset context; records that never reference them still decode (verify each) | synth hot: preset keep refused on churn | new context digest (two copies rewritten); LZRC impossible (dictionary stream defines the model) | prototype scrubbed keep, count records that still verify, bytes vs fresh selection | DF48 |
| D47-I3 | Precheck waste on refusal | one extra decode pass of the family when the guard refuses (dev synth cold cand 16.3 s vs nocarry 15.4 s) | the check must be exact | decode dead family records first; skip the live pass when no dead window hits the context AND the family never split (needs a split-free provenance bit) | DF48 |
| D47-I4 | Duplicate framing (D44-I1): record header 44 B and index entry 52 B both carry the 32 B digest | ~22% of small-object allocation is framing (DF44), up to 32 B/record | format change with fence, old-reader refusal, rebuild/repair evidence; does not preserve physical work | measure st_blocks at small-object populations with a header-without-digest prototype | successor (format owner) |
| D47-I5 | `keepUnchanged` proof re-encodes every record to compare | full re-encode cost on `repack -recompress -keep-unchanged` | proof semantics | prove codec-1/raw records by decode + digest as M1 does | low |
| D47-I6 | Interior-junction false refusals: DF33 samples the middle 64 KiB of large records, so a sample boundary is an interior position the joint rule cannot explain | not observed to decide a refusal on dev (refusals all had long runs) | conservative (refusal = incumbent) | log refusals whose uncovered runs are all < 16 B | low |
| D47-I7 | Test race: `TestDF35SmallContextFallsBackWithoutMembers` counts reads in an unsynchronized closure that parallel staging calls | race detector, DF46 and DF47 alike (`raw/race/race-attempt1.log`) | test-only; engine unaffected | make `calls` atomic, rerun race and root-qualify | next batch touching DF35 tests |

Negative / not adopted:
- Checking cover after staging and restaging on refusal: wasted a full staging pass (dev synth cold 18.0 vs 14.1 s).
- Plain carry of raw records from uncompressed packs: would keep compressible records raw (TestDF47RawCarry).
- Preset keep with deletions in hot packs: a deleted object's manifest is unique, so contexts that sampled it are
  refused; whether it was sampled depends on digests (timestamps). Keep is reliable for consolidation and moves.

## Handoff to DF48 (not launched)
- Transitions and identities: codec 0/1 records are self-contained (copy legal whenever the destination would
  code alone); codec 4 needs its pack's codec-5 context (identity: SHA-256 of the context bytes, copied verbatim);
  codec 6 needs its pack's codec-7 dictionary stream (DF46). A kept context must be live-covered at every keep.
- Invalidation sources (no persistent artifact exists): record deletion or overwrite + prune (live set), source
  damage (decode miss), family below thresholds, codec/blockLog change, `-recompress`.
- Safe negative signals: a refused context stays refused (its dead bytes do not come back); families that lost
  records since their context was chosen will usually be refused.
