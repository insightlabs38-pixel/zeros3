# DF50 handoff (evidence-ranked)

## Adopted contracts (zeros3.go)
| mechanism | contract | lifetime / purge |
|---|---|---|
| D50-D1 precise serving-cache purge | prune, compaction and repack evict only: manifests whose digest a prune retired, chunk/program entries tagged with one, untagged entries, entries read under an older authority generation, chunks no longer stored; descriptors always | in-process; fenced by chunk epoch, manifest shard and program generations; a 16384-digest tombstone ring refuses late inserts; unknown digest or ring overflow -> wholesale |
| exact retirement | a pruned row's manifest digest retires only if no kept row and not the key's current root names it | per prune frame, in `planHistoryRemoval`'s apply |
| D50-D2 producer source guard | `rgProducerSums` is trusted only when the embedded zeros3.go's token digest equals `rgProducerSource` | every code edit needs `ZEROS3_PRODUCER_UPDATE=1` (the guard test fails until then); DF49 -> DF50 misses every producer kind once |
Unchanged: verify/repair wholesale purge; 30 s revalidation; programs never re-read storage; plan-cache lifecycle
(complete-pass eviction); no persistent format, no new retention of pruned payload.

## Measured (h50 engine 718cbe01, h50b engine 30c6e903; final de677b0e differs from h50b in source-map comments)
- Hot signed reads after each prune: read CPU 0.80 / 0.79 of wholesale (geomean H1/H2/H4), p99 0.73-0.89,
  allocation 0.75-0.96, purge point +0.04-0.06 ms. Scan control 0.91-0.92. Authority generation moving every 4th
  cycle (post-holdout dev): 0.874.
- The canonical build has no VCS stamp; the stale-table hole reproduced (114 stale P hits, plan != cache-off)
  and is closed (R7). Cost +4.8 MB binary, 70-105 ms per optimizing process.

## Residual costs and failed/negative mechanisms
- P invalidations DF24-DF50dev: 14 of 26 transitions; pricing-only 0 (D45-I1 unsupported); physical entropy
  coders 2-3; admission plumbing 1; policy struct 2-3; real codec/matcher/planner the rest (`raw/phaseA`).
- The authority generation is global: any body publish/retire drops every authority-derived serving entry at
  the next purge point (D50-I9: per-content generation keyed by the authority record's content SHA).
- Untagged reads (snapshot, replica-internal history) still lose warmth at every purge point (D50-I6).

## Qualification debt and lanes (see README)
Full normal, both authority lanes, targeted race, mutants; NOT RUN: fuzz (no new parser of untrusted input),
SIGKILL (no durable state), WAN/real cloud. Carried flakes: FB03 hook-only, TestP3 calibration, B4 race.

## Next discriminating experiments
1. DF51 (compression-analysis identity): D50-I1 logical/physical split of P; replay DF43 -> DF44 (pack
   compressor) and DF32 -> DF33 (lzrc) with the retro tool; measure re-encode CPU vs stored envelopes.
2. D50-I9: per-content authority generation; measure H5 with real rebases (optimize passes with candidates).
3. D50-I6: tag replica history reads by the retained row's digest; signed versionId reads across prunes.
4. D50-I2/I3 analyzer cuts with mutation tests; D50-I8 cheaper guard (raw-byte digest or per-executable verdict).
