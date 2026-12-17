# DF35 ledger

Run token `f889433c0a00e27184c35441330ec2f2`; claimed 2026-12-04T14:09Z (4a1a76a) by fast-forward on research/next.

## Pins and reconciliation (at claim)
- Baseline: DF34 close `1f2444e28302e1b88f381314900af604bff61ce0` (DF34_PARTIAL; engine 07c18cfa, tested d4168f1).
  Frozen main `2ac9caba60cc050a595cefef7b791aa718803c0e` (unchanged). Go 1.27.0 (go.mod).
- Audit refs (read-only): `audit/df-f7-f14` 4e8644d3 (F19 closed; F16 DECISIONS/FINDINGS, F18 FRONTIER_QUEUE
  N7/D1/D3/D15/L2 read); `audit/dot` e00c7d41 (LR20 active; MA1/MA2/MA4/MA8/MA9/MA11, LR2 rows read).
- Q1 contract read; previous summary DF34/raw/qual/summary.tsv (2163 tests).
- Actual persistence graph (verified in code): journal `journal/visibility.log` is the only authority for
  visibility (J1 JSON frames by default; J2 groups, `journalbin` and `manifestbin` are opt-in research lanes,
  FB-09/FB-10); manifests are immutable CAS records named by UUID and bound by SHA-256 in the journal; packs
  hold chunk and manifest records (44 B header + 52 B index entry each); B3 namespace generations are paged
  (F16-003 retraction respected).

## Phase A cost map (DF34 engine, after the maintenance chain; B per object)
| store | total | payload | manifest | record framing | journal |
|---|---:|---:|---:|---:|---:|
| npmA (2,489 files) | 2,287 | 1,432 | 295 | 181 | 374 |
| jsonA (567) | 2,796 | 1,863 | 293 | 192 | 419 |
| synth 20K ~1 KiB | 1,511 | 664 | 292 | 192 | 362 |
| npmA, opt-in binary lane | 2,126 | 1,432 | 220 | 181 | 288 (J2 group framing ~128 B/PUT) |
Manifests are small JSON records that independent DEFLATE (empty window) only halves; small chunks likewise.

## Hypotheses and outcome
| # | hypothesis | outcome |
|---|---|---|
| H1 | small records repay a shared pack context; the existing pack-local preset layout (C13, `packlocaldict`) can carry it with no new format | confirmed: manifests 293-295 -> 132-135 B; holdout -6.5..-14.1%, aggregate -11.5%. Adopted |
| H2 | the opt-in binary lane is the cheaper route | refuted as primary lever: -7% on npmA and it needs J2 plus two format defaults; with H1 JSON manifests store smaller (133) than binary ones did (220). Hand-off I1/I4 |
| H3 | journal compaction (sealed compressed segments) | not built: new multi-file journal contract and retention side owner-gated (F18 D1); I2 |
| H4 | pack record digest dedup (F15-006) | not built: removes an independent scan anchor for ~3%; I5 |

## Milestones
- 14:11 Phase A; 14:25 explicit-context screening; 14:30 native context; positional split defect found and fixed.
- 14:44 budget screen (8/16/32 KiB) -> 16 KiB. Fast check found TestDF23NativeFeatureGate hanging: the refactor
  marked the cold LZRC dictionary as a preset and the fallback recursed; fixed before any commit (preset is now
  only set by the preset branches; the fallback runs once).
- ec0ecf2a engine + tests + FROZEN.md; holdout fetched after it; bb838b08 holdout receipts.

## Audit dispositions
| item | disposition | note |
|---|---|---|
| F16-001 / F16-002 / F18 D3 per-object metadata | partially fixed | manifest + small-chunk coding via the context; journal and framing remain (I1, I5) |
| F16-004 / F18 D1 journal history | defer (I2) | lossless sealing needs a journal-layout contract; no retention change made |
| F16-010 / F18 N7 open prefix hashing | defer (I2) | open times unchanged (raw/*.jsonl `open_s`) |
| F15-006 / Dot LR2 / F18 D15 pack framing | defer (I5) | LR2 found Elias-Fano inferior; offset geometry left for a pack-format batch |
| F18 L2 OT-1 | not applicable (architecture) | DF35 stays on the compatible path |
| Dot MA1-001, MA8-001 (binary manifest decode/projection CPU) | defer | binary manifests remain opt-in; no byte effect |
| Dot MA2-001, MA4-*, MA9-001, MA11-001 (scan/scratch CPU) | not applicable | no change to those paths |
| F8-002 / F18-006 store-copy identity (HIGH) | owner decision, untouched | DF35 changes no remote/collect code |

## Confirmation, qualification and close
- FROZEN.md committed in ec0ecf2a before the holdout fetch; R1-R3, R5 pass; R4 fails as written only on the
  byte-identical large controls (1-4 GET samples; post-holdout repeats show 2x noise on both engines).
- Mutants (in-place, restored): fallback off; price gate off; size bound off; record floor off: all killed.
- Final engine fa8c935a, tests frozen 76524ba1; strict root PASS with one exact L-20 acknowledgement; race clean;
  fuzz; old reader; reproducible build (raw/qualification.txt). FB08 stream-race hand-off from DF33 fixed in the test.
- At close: audit refs unchanged (4e8644d3, e00c7d41); main unchanged at 2ac9caba; every DF35 commit
  authored and committed by insightlabs38-pixel <insightlabs38@gmail.com>.

## Hand-off to DF36/DF37
- Per-object metadata after DF35 (npm-like, hot, after maintenance): manifest ~133 B, framing 181 B, journal
  374 B (JSON, never sealed). Synthetic 1 KiB: 1,119 B/object total at 16 KiB context (was 1,511).
- Compatibility: no new format; context packs need the existing `packlocaldict` feature (C13). Cold tier unchanged.
- Maintenance CPU on small-object stores 1.6-3.1x; if it matters, I6 (record groups per primed window).
- Next levers in order of bytes: journal (I1 compact records on J1 / I2 sealed segments), framing (I5), cold
  context (I3). Owner decisions pending: history retention for sealed journals, F8-002 store-copy identity.
