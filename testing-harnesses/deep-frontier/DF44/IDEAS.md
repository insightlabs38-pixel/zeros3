# DF44 ideas and ranked queue (stable IDs)

| ID | mechanism | measured opportunity (source) | constraint / risk | exact next experiment | owner |
|---|---|---|---|---|---|
| D44-I1 | Compact pack framing: one digest per record (header 44 B + index entry 52 B both carry SHA-256) | small-object stores after maintenance: framing (RecordHeaders + IndexBytes) = 3.84 MB of 16.9 MB (22.7%) on synth 1 KiB, 0.60 of 2.75 MB (21.8%) on g-small; dropping the duplicate digest is 32 B/record, ~7.6% / ~4.6% of the store (`raw/dev/dev1-*.jsonl`, after_maint.records) | new pack format: fence, previous-binary refusal, repair/verify/remote stubs that index by header digest | prototype a v-next index that stores (offset, len, codec) per entry and the digest once, measure st_blocks on synth/g-small and the open/scan cost | DF45+ (format owner) |
| D44-I2 | LZRC cold parse cost | cold rebalance after maintenance: `lzrcEncoder.encodeBlock` 65-78% of CPU (`find` 28-35% flat, `parse` 12-18%); 1.5 MB/s on g-net (`raw/dev/cold-prof-*`) | output-identical speedups only are free; altered parses change bytes and need frozen cold rules | per-function cycle profile; Depth/Nice sweep on the DF33 holdout (bytes vs CPU); exact early-exit for blocks the entropy screen passes but which end raw | DF45 |
| D44-I3 | DF33 dictionary-selection trials | `selectNativeDict` trial coding 26% of cold CPU on g-net (5 candidates x <= 2 MiB probe, each a full LZRC parse) | selection quality (DF33 R-rules); a cheaper screen changes choices | rank candidates by a cheap coverage estimate, trial-code the top 2 only; compare chosen dictionary and cold bytes on DF33 dev | DF45 |
| D44-I4 | Journal share of small-object stores | journal = 19% of g-small after maintenance (532 KB / 3,143 PUTs, 169 B each; synth 9%) | DF40 sealing runs on its own schedule; retention is owner policy | run the F16 lane with a seal step; attribute sealed vs raw tail | DF45 (metadata) |
| D44-I5 | Native encoder beyond 4 KiB, and for planner pricing | stdlib level 6 vs native on <= 4 KiB: native -1.2% independent, -2.6% preset; `xdDeflateLen`/flate is ~5% of DF43's optimizer CPU | records > 4 KiB amortize stdlib setup; a 4 KiB record hash table loses matches on long inputs | screen ratio/speed of a windowed native encoder at 8-64 KiB vs stdlib, then price the planner path | DF45 |
| D44-I6 | Canonical containers (DF30), segment decode (D42-I3/I6) | not re-measured in DF44 (no such family in dev or h44) | DF30's opt-in contract; Dot exact-replay variants held | carry DF30/DF42 experiments unchanged | later |
| D44-I7 | Cold packer layout variance | H44-units cold allocation spans 3.95-4.19 MB across 7 incumbent runs of identical input (`raw/posthold`); it failed R4/R6 as written | likely parallel staging order feeding batch composition / dictionary selection; determinism must not cost throughput | log batch boundaries and chosen dictionaries per run; make staging order a function of the batch (digest-sorted) and repeat 7 runs | DF45 (cold owner) |

Negative / not adopted in DF44:
- Chain depths 32-128 for the native encoder: <= 0.1% smaller than depth 16 at higher CPU (`raw/dev/screen.txt`).
- Larger small-record context (32 KiB): not retried; DF35 measured equal bytes to 16 KiB, which was the reason
  for its size, and removing the CPU cost does not change that byte result.

## DF32-DF44 architectural frontier (consolidated handoff; each batch's own holdout, not multiplied)
- Planning compute: DF32 first-pass optimize -85% CPU at identical plans; DF43 base-major trials 0.81x CPU, 0.85x
  RSS; DF41 releases lock-in after collection (R2 failed on one family). Pricing: DF34 accurate hot, cold under-
  priced (D41-I3 negative at 0.06%).
- Representation bytes: DF33 cold pack context -19.2% cold bytes (-14% store); DF35 small-record context -11.5%
  small-object stores at 1.6-3.1x maintenance CPU, now 0.29-0.43x of DF43's CPU at -0.6..-3.2% bytes (DF44);
  DF40 journal/metadata 0.43x per mutation, store 0.80x.
- Reads: DF36 rewritten-content reads -64% CPU; DF42 shared compiled programs 0.39x warm delta CPU.
- Maintenance/safety: DF37 online placement reaches window state at 0.50x drain time; DF38 managed backup roots
  and single-owner collection; DF39 authority gate and two engine defects fixed.
- Formats/fences now in force: packlocaldict (codec 4/5), packndict2 (codec 7 <= 256 KiB), journalcompact, sealed
  history (`history.zjm`), manifestbin; DF44 adds none. Authority: DF39 two-lane strict gate + G1 ledger.
- Open defects known at close: none in changed code. Known flakes (engine-independent, acknowledged): FB03, FB10,
  B4InFlightPutAcrossPass (hook lane only).
- Remaining inefficiencies, ranked by measured size: pack framing 22% of small-object stores (I1); maintenance
  passes are full scans (D43-I5/I6); cold LZRC parse 65-78% of cold CPU (I2); journal 9-19% of small stores (I4);
  cold layout variance (I7).

## Long-horizon hypotheses for DF45+ (not authorized; owner review)
Analytical cache longevity:
- Survives restart today: durable store state only (packs, dictionaries, journal, sealed history, protected
  roots). In-memory and rebuilt on open: DF24 plan cache, DF42 program cache, DF44 prepared contexts, DF27
  scheduler table. Rebuild costs: plan cache ~ first-pass planning (DF32/43 measured), a prepared context ~16 KiB
  of hashing (negligible), a program cache ~ one decode per frame.
- Safe semantic identities: content digests of inputs plus a codec/policy version (DF24 already keys this way);
  candidates for persistence are plan verdicts for (target, base, codec, policy) (D41-I6) and compiled programs
  (D42-I7). Each must be invalidated on policy change, software change of the coder, and pack rewrite of its bases.
  Next experiment: measure the cross-restart re-plan cost on the DF43 workload against a persisted verdict table.
Physical redundancy reservoirs:
- Dictionaries and contexts are per pack, duplicated per pack (two copies each). Hypothesis: a store-level shared
  context reservoir, protected like a root, would save copies, but it adds a cross-pack dependency that GC, repair,
  offload and backup must protect. Measure duplicate context bytes across packs first.
Reuse-preserving reclamation:
- GC and repack rewrite packs, which invalidates base locality and resets the pack contexts. Hypothesis: keep
  reusable records (contexts, shared bases) in place when a rewrite only drops dead neighbours. Erasure guarantees
  forbid retaining deleted bytes, so any reservoir may hold only live or derived-from-live data.
