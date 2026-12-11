# DF72 ideas and negatives

| id | observation | status | next |
|---|---|---|---|
| D72-H | Hysteresis (compress a raw pack only after it survived one pass) under 50% churn: 9.9 s CPU, 125 MB rewritten, mean 64 MB / final 75 MB vs default 12.4 s, 158 MB, 45 / 51 MB. Same CPU per MB saved (≈0.15 s/MB); it only delays the saving. | REJECTED | — |
| D72-W | Compress at seal time instead of in maintenance: a second writer path, the same bytes, and the deferred pass already reaches the reference footprint in 1–3 passes. | REJECTED | Revisit only if a compressing writer is shared with direct packs. |
| D72-R | Reads of compressed packs cost more: small GET p50 6.5 → 17 µs, 4 KiB range in 2 MiB objects 174 → 315 µs, whole-store CPU ×1.7. Hot, read-mostly, latency-bound stores may prefer raw. | KEPT (opt-out) | `-maintenance-recompress-raw=false` / `repack -raw-min-benefit 0`. A tier- or heat-aware admission (cold tier first, skip packs with recent reads) is the natural refinement; needs read-heat accounting. |
| D72-P | PUT p99 rises to 5.7–8.6 ms during a ~1.1 s compressing pass (idle 1.6 ms): fsync sharing on one device; GET is unaffected. Same as the baseline's explicit reference pass. | KEPT | An I/O-rate pace (bytes per second) for raw-only passes, which have no space urgency; measure on slower devices. |
| D72-E | Estimator error on mixed packs is up to 0.20 (mean 0.044, 52 packs). Admission is at a 0.25 margin of the pack, so a misjudged pack costs one rewrite or one deferred one. | ACCEPTED | A second-stage sample before writing a pack near the threshold. |
| D72-C | The incompressible-pack decision cache is in memory: every restart samples ≈128 KiB per raw incompressible pack again (0.28 MB on the 58 MB rand store, budget 4 MiB per pass). | ACCEPTED | A persistent "tried" bit needs a format change (pack trailer or sidecar). The DF47 invariant already covers every coded pack; only all-raw incompressible packs pay. |
| D72-S | Quiet-segment rotation uses an unchanged-size check across two idle passes and an 8 MiB floor. Small segments below the floor stay raw until they fill. | ACCEPTED | A time-based floor for very low-ingest stores. |
| D72-A | P3/P5 accounting (open segments, carry checks) is not relied upon: open segments are excluded from candidates and rotated only between passes, after the DF67 FB03 carry checks. | NOTE | — |
| D72-K | t1 skip-policy.tsv has no entries for the env-gated TestDF67Put/Open and TestDF69Build/OpenRetained (not DF72's; left untouched). | HANDOFF | Owners of DF67/DF69 harnesses or the t1 policy. |
| Q60-1 | `TestP3_RepackCrashPointsWithPipelinedStaging` heap fault at GOGC=5: base 3/6, candidate 4/6, same signature; its options take no DF72 path. | OPEN (pre-existing) | As DF69 Q60-1. |
