# F51: multitenant storage and shared content economics

Pin research/next d1a28c22c (DF164-DF167 integrated; fast and authority pass on 5eca37281; engine blob ca04c184). Candidate =
pin + patches/0001-0005 (engine blob e52efe2a). One 4-core VM, loopback, owned synthetic tenants (buckets); no credential,
policy or isolation testing. ZeroS3 has one static credential and no quotas: an *owner* here is a bucket or a set of buckets
an operator runs, so this audit is accounting, resource policy and physical layout among trusted owners, not isolation.

**Verdict.** Charge and set quotas by **standalone** bytes (what an owner's roots reach as if alone), plan retirement by
**exclusive** bytes, use **amortized** (equal split, the Shapley value of the union cost) only for internal chargeback.
Keep one shared store per group of trusting owners; separate stores only where sharing is near zero and instant
retirement or separate processes matter. Three native gaps were real and are closed by the candidate: per-bucket stats
count current objects only (no history, snapshots or uploads), upload admission was one FIFO across owners, and settled
packs mix every owner so retiring one frees almost nothing until a full repack.

## Results (raw/; plan frozen in FROZEN.md before held-out inputs existed; dev = libuv windows + zlib)
| question | dev | held-out (redis 7.2, valkey, curl, jq) | frozen bar |
|---|---|---|---|
| H1 retiring an owner frees its exclusive chunk bytes | exact (tests) | exact: 58,444,651 = 58,444,651 (team-v) | PASS |
| H2 charge moved by other owners' actions: logical / standalone / exclusive / amortized | 0 / 0 / 91% / 29% | 0 / 0 / 30% / 15% | PASS |
| quota (1.05x) decisions flipped by others: logical / standalone / exclusive / amortized | 0 / 0 / 3 / 3 | 0 / 0 / 4 / 0 | (reported) |
| H3 per-bucket stats (current only) / owner standalone | 0.29 (team-a) | 0.30 redis, 0.48 curl | PASS (<= 0.5) |
| logical bytes (S3/RGW-style quota) / standalone | 3.1x (team-a) | 2.5x redis, 3.8x curl | (reported) |
| H4 separate settled stores / one shared store | 1.39x (forked windows) | 1.024x; unrelated owners share 0% | FAIL (bar 1.1x) |
| H5 retirement: gc + default repack share of reclaim; full repack read / freed | 9%; 25x | 21%; 8.5x | PASS |
| H6 fair admission: small tenants ops/s cand/pin; bulk | 4.3x; 1.14x | meta 1.28x, build 1.23x; ingest 1.02x | FAIL (bar 2x) |
| H7 share cap: small ops/s cap/cand; bulk | 1.47x; 0.99x | 1.40x, 1.39x; ingest 0.94x | FAIL (bar 0.95x): not adopted |
| cost: `stats -by-owner` / one `stats -bucket` (mean of four) | 1.18-1.31x | 1.06-1.45x (469-662 ms) | PASS (<= 1.5x) |
| H8 after `repack -owner-groups`: gc alone / today's gc + 2 repacks; final size vs today | dev 83%, 0.996x; held-out (post hoc) 84%, 1.067x | fresh (lua, tmux, zstd) 99.6%, 0.988x | PASS |

- **Physical bytes are mostly not records.** In the settled held-out store live chunk records are 11.6 MB, pack overhead
  (headers, index, dictionaries, constructed references) 11.1 MB, manifests 6.7 MB, journal 5.9 MB of 35.4 MB. A bill of
  record bytes alone would charge a third of the disk; `stats -by-owner` splits pack overhead by each owner's live share.
- **Isolation is cheap only for unrelated owners.** Separate stores cost 2.4% held out (redis 7.2 and current valkey share
  3% of content) but 39% for two windows of one project on dev; they also double idle memory (shared 55 MB RSS; three of
  the four separate servers 30 + 43 + 22 MB) and small stores keep unsealed journals.
- **Retirement in a shared store is a rewrite problem.** Held out, gc freed 0.56 MB and the default repack 1.74 MB of
  10.8 MB; the rest needed a full repack reading 72.8 MB. Packs mixed all four owners (one 24 MB pack held 44/33/12/11%)
  even when tenants arrived one after another (raw/ho/layout). Grouping records by owner fixes that (H8): after one
  regroup (held out it read 154 MB and wrote 28 MB in 18 s), gc alone frees 9.7 MB with no rewrite.
- **Fair admission removes queueing, not contention.** With bulk 16 MiB uploads x32, a 4 KiB tenant fell from 1,318 to
  7.4 PUT/s under the FIFO gate; fair order gives 31.5 (p50 553 -> 112 ms), bulk unchanged. The rest is CPU and device
  contention (bulk at 2 streams leaves the small tenant 1,133 PUT/s, at 8 streams 125: perf-book 13.2, USL); weighting CPU
  inside ingest is Astra's runtime scheduling, not tenant policy.

## Candidate (patches/, `git am` on d1a28c22c; engine blob e52efe2a; author and committer insightlabs38-pixel)
0001 `stats -by-owner [-owners FILE]`: one reachability scan (new `owned` hook beside the tier planner's root observer)
gives per owner logical bytes by root category and standalone, exclusive, shared and amortized chunk, stored-record,
manifest and pack-overhead bytes; columns sum exactly to the live totals; a damaged store is refused. 0002 upload slots
queue per owner (bucket or `serve -owners FILE`); a freed slot goes to the waiting owner holding the fewest, FIFO within
an owner; slot count, 30 s wait and SlowDown unchanged. 0003 `repack -owner-groups [-owners FILE]` also selects packs
whose live records span owners and writes each owner's records (and the shared ones) into packs of their own. 0004
OPERATIONS.md. 0005 source map, rgProducerSource. No stored format, journal or route change.
Tests (raw/tests): 9 new tests pass in normal and retire-all modes and under race (with TestDF26SlotGate); the 39 named
neighbours that run (stats, gate, repack and reachability users) pass on pin and candidate alike, except
TestAuthorityHardCodecsFeatureLifecycle in retire-all mode, which fails identically on the pin. Mutations (dropping snapshot or upload roots, global FIFO, no owner split) fail tests.
Held-out churn, retirement and fairness ran on the first candidate (blob 305ff3c6: the same accounting and gate code);
the owner-group runs (dev, held-out post hoc, fresh) on e52efe2a.

## Alternatives (evidence -> decision)
| family | evidence | decision |
|---|---|---|
| logical bytes (S3 billing, RGW max_size) | leak-free, stable, but 2.5-3.8x over cost on histories | keep as object/size limit, not storage cost |
| standalone (own dedup) | 0 change from others in every step; equals an owner's bundle/backup | charge and quota basis |
| exclusive (marginal) | exact retirement saving; moves 30-91% on others' actions, reveals sharing | operator planning only |
| amortized / Shapley | budget-balanced; moves 15-29%, reveals sharing counts | internal chargeback among trusting owners |
| per-owner salted dedup in one store (per-tenant CAS keys) | same dedup loss as separate stores (2.4-39%) | not built: only a confidentiality need justifies a format change |
| separate stores per owner | instant retirement, 2x memory, 2.4-39% bytes | for unrelated or untrusted owners |
| share cap on upload slots | +40% small tenants, -6% bulk held out | rejected (bar) |
| owner-grouped repack | gc alone frees 83-100% of what reclaim takes today (0-7% without); final size 0.988-1.067x; one regroup reads the store | adopted (0003), offline |

## Path and limits
Land 0001-0003 (offline, opt-in, no format change). Quotas: enforce on standalone bytes from a periodic `-by-owner` scan
(RGW also trusts cached stats, rgw_bucket_quota_ttl 10 min), refusing new PUTs of an owner over quota; overshoot is one
interval of its ingest, the scan 0.5 s for 150 MB live here; a per-PUT standalone check needs an incremental per-owner
chunk index (not built). Online maintenance does not group by owner yet. Falsifiers: an owner set where standalone
diverges from a separate store's settled bytes, or groups that cost more than 5% compression on real data. Limits: one
VM, page cache warm, synthetic fairness bodies, no second host or real tenants; typed roots (volumes, trees) are one owner
`~volumes`; final DF gates, broad race and full qualify not run (out of scope). perf-book has no chapters branch (main read).
