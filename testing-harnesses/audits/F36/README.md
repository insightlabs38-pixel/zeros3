# F36: remote cold-tier lifecycle and economics

**Verdict.** ZeroS3's remote cold tier is safe through every fault and crash
window tested, but what it costs depends on a price ratio that no fixed
cleaning threshold can follow. The incumbent rule (repack below 50 % live,
`pin`) costs 1.00x to 1.16x the cheapest arm where reading back is free (S3
Standard in-region). On S3 Glacier Instant Retrieval prices it costs 1.4x to
2.2x the cheapest in 9 of 11 workloads. The exceptions are append (1.01x) and
the real test-file history (1.10x). Never cleaning, or a cleaner matched to
those prices, is cheapest on Glacier IR. Never costs up to 2.2x the cheapest
in-region on S3 Standard and 3.3x on B2. An object-level economic cleaner
whose only inputs are the price ratios (`cb`, frozen formula, no tuned
threshold) was within 1.10x of the cheapest arm in 29 of 30 held-out cells
(mean 1.016x). The best fixed rule had a mean of 1.18x. Four of the six
frozen hypotheses and the A/A control passed. H1 failed because churn kept
0.65 live, above the 0.6 bound. H2 failed because pin was within 1.10x in
zero-fee scenarios for only 2 of 6 dev workloads. Three more findings set the
direction:

1. **Proof freshness is the hidden cost.** A full re-read every 13 weeks costs
   0.6 to 0.8 % of storage on in-region S3 Standard, but 0.7x to 2.3x storage
   on Glacier IR and about 1x storage with internet egress. LIST costs nothing,
   but it cannot see silent corruption. F33's LastModified rule can also be
   fooled by a multipart upload or a backend clock 30 s behind. An ETag rule
   is not fooled by either.
2. **Bundling never forms under online placement.** Every small-workload
   object held exactly one pack (H6), so small stores pay per-object request
   and minimum-size charges for 0.15 MB objects.
3. **Offload read-back doubles transfer.** GET bytes were 1.01x to 1.07x PUT
   bytes in every never run (H5), so on any tier with retrieval or egress fees,
   verification costs as much transfer as the upload.

Pinned to research/next `619728c81` (DF92/DF93 integrated), read-only. Go
toolchain from that tree. Rules were frozen in `FROZEN.md` (`40837d70f`)
before any scored run. The engine is changed only by the inert lab hooks in
`patches/lab-hooks.patch`, applied in a disposable worktree; nothing on this
branch touches production source or defaults.

## Evidence categories (never mixed)

| category | what | used for |
|---|---|---|
| 1 real external object storage | anonymous, read-only requests to one public AWS S3 bucket (`noaa-ghcn-pds`, one 1.33 GB object) | clock offset, LIST and HEAD semantics, range GET latency (`raw/cat1-s3-public.json`) |
| 2 network-emulated endpoint | DF80 netproxy (research/next `6242943a4`, built unchanged) as a separate process on loopback, in front of the lab endpoint | cold-read latency and TTFB |
| 3 in-process simulated | ZeroS3's own S3 server in the test process (`httptest`), requests and bytes counted at the endpoint | every lifecycle, cost, fault and crash result |

**Not done: economics on a real external backend.** No disposable bucket was
provided, and the AWS credentials in the environment were not issued for this
audit. They were not used and no billable resource was created. Every dollar
figure is a category 3 request and byte count multiplied by list prices.

## Architecture map (pinned `zeros3.go`)

| piece | where | behaviour that matters here |
|---|---|---|
| offload | `remoteOffload` 53842, `upload` 54228 | one PUT up to 16 MiB (`remotePartBytes`), else multipart with 4 parts in flight; HEAD; full GET read-back with SHA-256 check; then sidecar `<id>.remote` and stub. Bundles form only when one call sees at least 2 pending cold packs below 1 MiB. |
| online maintenance | `maintSelectPacks` 47459, `maintSelectPlacement` 48452, `maintRemote` 48576 | repacks packs below `MaxLivePercent` (50), remote stubs included; `remoteCompactions` 48551 rewrites every member of an object below 50 % live; the hot-to-cold rewrite makes one cold pack per pass and offloads it in the same pass, so bundles almost never form. DF72 raw recompression also rewrites remote raw packs. It is off in every scored arm. |
| retirement | `remoteRetiredSuffix` 50944 | a replaced stub's sidecar is renamed `.remote-retired`; the object stays |
| collect | `remoteCollect` 54463, `abortStaleUploads` 54649 | deletes listed objects that no live sidecar names once they are older than `remoteGrace` (15 min, 50964), measured from LastModified or retirement time; aborts stale multipart uploads; needs the DF38 managed owner |
| cold read | tunables at 50953-50963 | 16 KiB page alignment, 64 MiB page cache, 8 MiB largest GET, 256 KiB gap merge, 4 MiB read-ahead, 8 concurrent requests (2 kept for demand) |
| history | `maintPruneHistory` 48359 | keep-last-N per key; deleted keys keep their versions |

Rewrite order (from the crash sweep): download the old objects, write the new
pack locally, retire the old sidecars, upload, HEAD, read back, publish the
sidecar, then collect. Old objects are deleted only by collect. Live data
being moved always has a verified local copy before its old object is retired.

## Prior work crosswalk

| audit | what F36 takes or tests |
|---|---|
| DF22/DF23 | remote pack layout and read tunables (taken as is) |
| DF38 | managed owner required by collect (kept) |
| DF72 | raw recompression rewrites remote objects; measured as a separate cleaner, off in scored arms |
| DF80 | netproxy reused for category 2 |
| F33 | partial liveness reproduced (H1); its LastModified proof rule tested against clock skew and multipart semantics; its long-term ideas (rolling proof refresh, Cumulus cleaning) evaluated here |
| F35 | group commit not redone |
| F37 | no cross-domain parity or repair here |

## Literature (read from primary sources; thresholds recomputed, not copied)

- **Cumulus** (Vrable, Savage, Voelker, FAST'09). Its utilization is the share
  of a segment's bytes referenced by the current snapshot, and it cleans
  segments below a threshold. Its cleaning is not in place: the client
  re-uploads still-needed data at the next backup from its local source, so it
  never downloads. The cost-optimal threshold at 2009 S3 prices was about 0.4.
  The paper says the ideal threshold "stabilizes around 0.5-0.6 when storage is
  at least ten times more expensive than network upload". ZeroS3's cold tier
  holds the only copy, so cleaning has to read the live bytes back. That adds
  a retrieval and egress term Cumulus never paid, so its alpha does not
  transfer. That term is why `cb` uses K = (egress + retrieval) / weekly
  storage per byte.
- **Pastiche** (Cox, Murray, Noble, OSDI'02). Before each snapshot it asks
  random spot-check queries of stored chunks, and a holder that lost a share r
  of chunks escapes q queries with probability (1-r)^q; checking about 0.1 %
  of chunks is enough against systematic loss. That gives assurance only at
  the moment of the check, so it bounds detection of mass loss, not the age of
  any one object's proof. Rotation bounds the age.
- **S3 semantics.** The S3 User Guide (quoted via two secondary pages; the
  AWS pages render client side) says that for multipart uploads the creation
  date is the date the upload was initiated. A LIST LastModified can therefore
  predate a proof taken while the upload was in flight. ZeroS3's own endpoint
  reports completion time instead (`raw/proof-tests.log`), so the lab models
  the S3 behaviour with a LIST rewrite hook.

## Frozen hypotheses and results

Scored: 208 lifecycle runs. That is 12 arms x 17 runs: dev is 5 synthetic
workloads x 2 seeds plus real-dev; held-out is fanout x 2 seeds, edit, small,
immutable and real-held. Add 4 A/A runs. All 208 runs passed their content
check. Raw data: `raw/scored.jsonl.gz`, `raw/aa.jsonl.gz`; tables:
`raw/analysis-tail26.md` (frozen metric), `raw/analysis-tail0.md` and
`raw/analysis-tail52.md` (tail sensitivity).

| | rule (FROZEN.md) | result | verdict |
|---|---|---|---|
| A/A | never and pin on edit seed 1 twice agree within 1 % in every scenario | largest difference 0.28 % (pin), 0 % (never) | pass |
| H1 | under never, edit, churn and fanout end below 0.6 live, and every DELETE removes a wholly dead object | edit 0.50 / 0.48, fanout 0.37 / 0.34, **churn 0.65 / 0.65**; never cleaned 0 objects and read back no live data beyond verification (GET/PUT 1.01-1.07), so its 565 DELETEs were collect of objects no live sidecar named; deep verify after the full lifecycle is clean for never on edit, churn and fanout (`raw/verify.log`) | **fail** (churn above 0.6) |
| H2 | pin within 1.10x in zero-fee scenarios for at least 4 of 6 dev workloads, and at least 1.30x in S3GIR-region for at least 4 of 6 | zero-fee: 2 of 6 (churn, immutable); misses: append 1.15-1.26x, edit 1.07-1.15x, small 1.13x and real-dev 1.17x on B2; GIR: 5 of 6 (append 1.01x) | **fail** (first half) |
| H3 | matched cb within 1.10x in at least 90 % of held-out cells, mean below never, pin and every thr | 29 of 30 (97 %), mean 1.016; never 1.27, pin 1.32, thr25 1.18, thr50 1.32, thr75 1.73, thr90 2.29; the one miss: small, S3std-region, 1.108 | pass |
| H4 | no fixed arm within 1.10x in every scenario of any held-out workload | none | pass |
| H5 | in never, GET bytes at least 0.95x PUT bytes | 1.01-1.07x in all 17 never runs | pass |
| H6 | in small, at most 5 % of remote objects hold more than one pack | 0 % in every arm | pass |

R2 Standard and R2 IA have no cb arm of their own, so H3 is scored on the six
scenarios that have one. Evaluated with the cb arm of nearest parameters
(cb:S3std-region for R2std, cb:S3IA-region for R2IA), the R2 cells come in at
1.002x to 1.091x: unscored, but consistent.

**Tail sensitivity.** The frozen metric adds 26 weeks of storage for the
final remote bytes. The verdicts hold at 0 and at 52 weeks. At tail 0, H3
passes with 28 of 30 (two S3IA cells at 1.12x and 1.14x), and never's mean
drops to 1.16 because cleaning has less time to pay back.

### Held-out lifecycle (sum over seeds, `raw/summary-held.md`)

| workload | arm | final live | remote GB-weeks | GET/PUT bytes | S3std-region $ | S3GIR-region $ |
|---|---|---|---|---|---|---|
| fanout | never | 0.35 | 14.23 | 1.02 | 0.197 | 0.082 |
| fanout | pin | 0.92 | 7.95 | 1.50 | 0.094 | 0.170 |
| fanout | cb:S3std-region | 1.00 | 7.38 | 1.82 | 0.090 | 0.344 |
| fanout | cb:S3GIR-region | 0.48 | 12.15 | 1.03 | 0.154 | 0.078 |
| edit | never | 0.49 | 5.33 | 1.02 | 0.079 | 0.032 |
| edit | pin | 0.86 | 4.06 | 1.42 | 0.052 | 0.059 |
| edit | cb:S3std-region | 0.99 | 3.62 | 1.94 | 0.049 | 0.220 |
| edit | cb:S3GIR-region | 0.55 | 5.08 | 1.06 | 0.072 | 0.033 |
| small | never | 0.55 | 0.43 | 1.07 | 0.0069 | 0.0155 |
| small | pin | 0.90 | 0.29 | 1.64 | 0.0059 | 0.0303 |

Remote bytes over time (fanout seed 101, live fraction at weeks 5/10/15/20/25):
never 1.00/0.64/0.48/0.39/0.37; pin 1.00/0.90/0.88/0.89/0.90;
cb:S3std-internet 1.00/0.73/0.75/0.75/0.74; cb:S3GIR-region
1.00/0.64/0.57/0.48/0.48. The economic cleaner settles at a liveness that
depends on the price ratio. No threshold appears in it.

## Cleaning economics (derived, not copied)

Keeping an object costs its dead bytes times the time they would stay. A
rewrite costs reading the live bytes once to carry them and once to verify the
new object (2·K·live), plus about 3 GET-class and 2 PUT-class requests (R0),
plus any minimum storage duration the old object forfeits. Measured in
byte-weeks of storage:

    rewrite when dead · min(52, max(age, 1)) > 2·K·live + R0 + size · max(0, MinDur − age)

| scenario | K | R0 (byte-weeks) | MinDur (weeks) | break-even live fraction for an old object of 4 MB, 26-week horizon |
|---|---|---|---|---|
| S3std-region, R2std, B2 | 0 | 2.1e6 / 2.4e6 / 0 | 0 | about 0.98 (clean almost anything dead) |
| S3std-internet | 17.0 | 2.1e6 | 0 | 0.42 |
| S3IA-region | 3.5 | 8.0e6 | 4.3 | 0.73 |
| S3GIR-region | 32.6 | 7.6e7 | 12.9 | 0.08 |
| S3GIR-internet | 130.4 | 7.6e7 | 12.9 | 0.02 |

(Break-even live fraction f = (h·size − R0) / (size·(h + 2K)), h = 26.) On
Glacier IR the request term R0 alone equals storing 76 MB for a week, so small
objects are almost never worth cleaning there. A
single fixed alpha cannot hit 0.98 and 0.08 together, which is why H4 holds:
every fixed arm is more than 1.10x off somewhere. Where reads are free, the
age term does all the work. Where they are not, an object is cleaned only
when it is mostly dead and old enough to have paid its minimum duration.

**Price sensitivity.** Every cost was computed under all eight price sets
(`raw/analysis-*.md`). The ranking flips at the ratio K: pin and the
high-threshold arms are near the cheapest at K = 0, and at K ≥ 17 pin costs up
to 2.2x and thr90 up to 6.7x the cheapest. `cb:B2` (K = 0) run on Glacier IR
prices with internet egress costs up to 9.5x the cheapest arm,
so matching the cleaner to the provider matters more than any other choice.

**Server-side copy (block reuse) bound.** Suppose cleaning moved no bytes
(UploadPartCopy, checksum instead of read-back). The cheapest it could be is
the K = 0 cleaner's storage and requests plus never's verification transfer.
That bound saves 9 to 19 % against the best arm in internet-egress cells,
nothing in-region, and loses on Glacier IR, where copies still pay retrieval
(an assumption from AWS's pricing model, not measured). That is not material
enough to build here: see IDEAS.md.

## Proof freshness economics (`code/proof.py`, `raw/proof.jsonl`)

A proof is a full GET checked against the object's SHA-256. The offload
read-back counts as the birth proof, and a rewrite proves its new object for
free. The simulation ran over each scored run's object lifetimes plus 26 quiet
weeks. Figures are proof cost as a share of the run's storage cost, median
over the five held-out workloads.

| policy | p99 proof age (weeks) | share of bytes older than 13 weeks | S3std-region | S3std-internet | S3IA | S3GIR | B2 |
|---|---|---|---|---|---|---|---|
| rotate, max age 13 (oldest first) | 12 | 0 | 0.6 % | 106 % | 23 % | 225 % | 0 |
| rotate, max age 4 | 3 | 0 | 1.0 % | 396 % | 84 % | 822 % | 0 |
| random, P(age > 13) ≤ 1 % | 11 | 0.4 % | 1.1 % | 491 % | 105 % | 1035 % | 0 |
| half the rotate-13 budget, oldest first | 20 | 13 % | 0.6 % | 84 % | 21 % | 194 % | 0 |
| rotate 13 with four 64 KiB range proofs per object | 12 | 0 | 1.0 % | 8.7 % | 5.8 % | 99 % | 0 |
| LIST only | 49 | 61 % | 0.5 % | 0.5 % | 1.8 % | 11 % | 0 |

(Rows are never's numbers. Cleaning arms prove less, since rewrites renew
proofs: rotate-13 on Glacier IR costs 69 % of storage under cb:S3std-region
and 158 % under pin.)

- **Rotation dominates random sampling.** For the same 1 % tail bound,
  random sampling needs p = 1 − 0.01^(1/13) = 30 % of objects a week, about
  4.6x the bytes of rotation. Random sampling earns its keep only for
  Pastiche's goal: q random spot checks catch a loss of share r with
  probability 1 − (1−r)^q (q = 300 finds a 1 % loss 95 % of the time). That
  is a cheap alarm next to rotation, not a substitute for it.
- **Budgeted refresh** degrades smoothly. Half the budget leaves 13 % of bytes
  past the target and a p99 age of 20 weeks.
- **Range proofs** check per-record hashes on a few ranges. They detect a
  missing or truncated object, and damage that covers a sampled range, but not
  a few flipped bytes elsewhere. They cut internet-egress proof cost 12x. On
  Glacier IR the $0.01 per 1,000 GETs dominates, so they save only about half.
- **LIST cannot prove payload integrity** (`TestF36ProofList`). A same-size
  silent corruption passes both the LastModified and the ETag rule, and only
  the full read fails. LIST proves presence and size only.
- **F33's clock-skew assumption.** On real S3 the server clock was 0.93 to
  1.20 s ahead of ours (30 HEADs), inside F33's 5 s. In the lab, a replacement
  after the proof with the endpoint clock 0 or 3 s behind is caught by both
  rules. At 30 s behind, the LastModified rule accepts the replaced object and
  the ETag rule does not. A multipart replacement begun before the proof and
  completed after it fools the LastModified rule under S3 semantics at any
  skew; the ETag rule catches it. LIST LastModified on real S3 has 1 s
  resolution (`.000Z`).

## Cold reads and layout (categories 2 and 3; `raw/reads.md`)

Each read reopens the store (no page or disk cache) and reads one current
key whole (`full`) or one 64 KiB range (`range64k`) after the lifecycle.
Links: `c2-*` is the netproxy process (category 2), `c3-*` is in-process
pacing (category 3). The two are reported side by side, never pooled. All 29
read runs passed their content checks. The full table (5 arms, plus real-dev)
is `raw/reads.md`, with raw records in `raw/reads.jsonl.gz`.

| link | workload | kind | arm | reads | GETs/read p50 (max) | GET bytes / bytes asked | ms p50 | p95 | p99 | TTFB ms p50 | p95 |
|---|---|---|---|---|---|---|---|---|---|---|---|
| c2-20ms-200M | edit | full | cb:S3GIR-region | 100 | 6 (11) | 1.22 | 59.9 | 80.6 | 106.0 | 37.9 | 62.0 |
| c2-20ms-200M | edit | full | never | 100 | 6 (12) | 1.22 | 60.6 | 79.4 | 106.9 | 39.1 | 62.2 |
| c2-20ms-200M | edit | full | pin | 100 | 6 (11) | 1.21 | 58.3 | 74.8 | 98.4 | 37.9 | 58.0 |
| c2-20ms-200M | edit | range64k | cb:S3GIR-region | 100 | 1.5 (3) | 1.43 | 21.3 | 42.3 | 43.6 | 21.2 | 22.2 |
| c2-20ms-200M | edit | range64k | never | 100 | 1.5 (3) | 1.39 | 21.5 | 42.4 | 45.0 | 21.3 | 23.8 |
| c2-20ms-200M | edit | range64k | pin | 100 | 1.5 (3) | 1.44 | 21.3 | 42.0 | 43.3 | 21.2 | 22.1 |
| c2-20ms-200M | fanout | full | cb:S3GIR-region | 60 | 5 (10) | 1.15 | 62.0 | 71.5 | 78.7 | 32.7 | 53.5 |
| c2-20ms-200M | fanout | full | never | 60 | 5 (11) | 1.15 | 61.8 | 72.6 | 81.4 | 38.2 | 52.5 |
| c2-20ms-200M | fanout | full | pin | 60 | 5 (10) | 1.16 | 62.7 | 77.6 | 79.7 | 39.9 | 58.5 |
| c2-20ms-200M | fanout | range64k | cb:S3GIR-region | 60 | 2 (3) | 1.42 | 21.4 | 24.8 | 42.5 | 21.3 | 23.9 |
| c2-20ms-200M | fanout | range64k | never | 60 | 2 (3) | 1.41 | 21.4 | 24.3 | 42.2 | 21.3 | 22.3 |
| c2-20ms-200M | fanout | range64k | pin | 60 | 2 (3) | 1.42 | 21.6 | 27.4 | 42.0 | 21.4 | 25.5 |
| c2-60ms-50M | edit | full | cb:S3GIR-region | 100 | 6 (11) | 1.22 | 225.8 | 301.4 | 408.7 | 137.5 | 230.1 |
| c2-60ms-50M | edit | full | never | 100 | 6 (12) | 1.22 | 223.6 | 294.1 | 408.0 | 137.2 | 215.4 |
| c2-60ms-50M | edit | full | pin | 100 | 6 (11) | 1.21 | 221.9 | 298.1 | 386.0 | 137.9 | 240.9 |
| c2-60ms-50M | edit | range64k | cb:S3GIR-region | 100 | 1.5 (3) | 1.43 | 70.6 | 129.7 | 141.3 | 69.8 | 74.7 |
| c2-60ms-50M | edit | range64k | never | 100 | 1.5 (3) | 1.43 | 72.0 | 131.3 | 145.7 | 69.9 | 75.6 |
| c2-60ms-50M | edit | range64k | pin | 100 | 1.5 (3) | 1.44 | 70.7 | 134.0 | 139.4 | 69.8 | 75.5 |
| c3-20ms-200M | edit | full | cb:S3GIR-region | 100 | 6 (11) | 1.22 | 49.8 | 69.6 | 77.3 | 29.4 | 54.0 |
| c3-20ms-200M | edit | full | never | 100 | 6 (12) | 1.22 | 49.9 | 72.0 | 79.8 | 29.0 | 54.1 |
| c3-20ms-200M | edit | full | pin | 100 | 6 (11) | 1.21 | 48.4 | 68.2 | 76.9 | 29.5 | 54.0 |
| c3-20ms-200M | edit | range64k | cb:S3GIR-region | 100 | 1.5 (3) | 1.43 | 25.5 | 46.4 | 52.1 | 25.2 | 26.7 |
| c3-20ms-200M | edit | range64k | never | 100 | 1.5 (3) | 1.42 | 25.3 | 47.2 | 52.1 | 25.1 | 26.6 |
| c3-20ms-200M | edit | range64k | pin | 100 | 1.5 (3) | 1.43 | 25.4 | 48.4 | 51.8 | 25.2 | 26.6 |
| c3-20ms-200M | fanout | full | cb:S3GIR-region | 60 | 5 (10) | 1.15 | 61.5 | 77.9 | 89.2 | 30.3 | 56.5 |
| c3-20ms-200M | fanout | full | never | 60 | 5 (11) | 1.14 | 62.2 | 80.5 | 90.3 | 31.1 | 57.5 |
| c3-20ms-200M | fanout | full | pin | 60 | 5 (10) | 1.16 | 63.1 | 76.9 | 94.1 | 31.4 | 57.7 |
| c3-20ms-200M | fanout | range64k | cb:S3GIR-region | 60 | 2 (3) | 1.42 | 25.3 | 27.0 | 47.5 | 25.2 | 26.7 |
| c3-20ms-200M | fanout | range64k | never | 60 | 2 (3) | 1.40 | 25.9 | 32.6 | 47.6 | 25.4 | 29.3 |
| c3-20ms-200M | fanout | range64k | pin | 60 | 2 (3) | 1.40 | 25.7 | 31.5 | 48.4 | 25.2 | 28.2 |

- **Cleaning does not change cold-read cost here.** GETs per read, overfetch
  and latency are the same for never, pin and the economic arms, within
  noise. The 5 to 6 GETs for a 0.5 to 1 MB key come from the key's records
  being spread over the objects of the steps that wrote them, not from dead
  bytes. In the real history, pin cut the worst read from 23 GETs to 10, but
  p50 stayed 1 GET.
- **Overfetch** is 1.14x to 1.22x for whole keys and 1.39x to 1.44x for a
  64 KiB range (16 KiB page alignment plus record boundaries). For
  compressible data (real-dev), GET bytes are 0.47x the logical bytes, so
  overfetch against logical size is not meaningful there.
- **Latency follows round trips.** A 64 KiB range costs about one RTT (21 ms
  at 20 ms, 70 ms at 60 ms). A whole key costs about 3 RTT at p50 on the
  20 ms link, since the 8 concurrent requests overlap most of its 5 to 6
  GETs. On the 60 ms, 50 Mbit/s link, transfer adds about a quarter more. The proxy process adds
  about 10 ms at p50 over in-process pacing for whole keys.

Real S3 range GETs (category 1, one object, 30 each): time to first byte
after TLS p50 0.161 s (16 KiB), 0.150 s (1 MiB), 0.139 s (8 MiB); totals p50
0.237, 0.381 and 0.552 s. A request costs about 150 ms before any byte, so
GET count, not bytes, sets cold-read latency at these sizes. Against that, a
16 KiB alignment overfetch of 1.2x to 1.4x is cheap. Cleaning changed neither
GETs per read nor latency in the edit workload. Per-object fan-out comes from
the edit pattern, not from dead bytes.

## Correctness evidence (`code/zeros3_f36fault_test.go`, `raw/faults/`)

Every scenario checks that every current key reads back with the same
SHA-256, that deep verify is clean, and that after fault-free passes and a
collect no listed object lacks a sidecar.

| test | result |
|---|---|
| upload fails (500 on PUT/POST of the new object) | pass errors; content intact; old objects retired; next passes upload and collect; 0 orphans |
| upload acknowledged but not stored | read-back finds 0 bytes, sidecar not published; recovery clean |
| read-back returns a flipped byte | SHA-256 mismatch, sidecar not published; recovery clean |
| new object invisible to HEAD/GET twice (delayed visibility) | treated as a failed upload; recovery clean |
| DELETE fails | collect errors, retired sidecars kept (3), objects kept; next collect deletes them |
| LIST omits everything | collect drops the retired sidecars and the 3 old objects become orphans that the next collect deletes (reclaim delayed by one collect, no loss) |
| LIST adds a phantom entry | harmless; nothing deleted wrongly |
| crash sweep, single PUT: child process killed at each of the 23 endpoint requests of a cleaning, before or after the request is applied (46 points) | 46/46: restart reads correct, deep verify clean, recovery passes converge, 0 orphans, 0 live sidecars naming unlisted objects |
| crash sweep, multipart (2 MB keys, 5 MiB parts): 88 requests x 2 (176 points) | 176/176, same checks. At most 1 multipart upload was in progress at a crash, and none remained after recovery: collect aborted it. |
| paused reader across rewrite and collect (grace 0 and 15 min), 3 concurrent readers over all keys | no wrong bytes and no read errors in 564 and 636 concurrent reads. **Limit:** the paused reader's remaining bytes came with 0 GETs, so this test did not read from a collected object; the reclaim window is covered only by the grace design. |
| damaged objects behind the engine's back (missing, truncated, one flipped byte, a flipped byte every 64 KiB) | reads fail or return correct data, never wrong bytes; deep verify reports 6, 6, 1 and 5 issues. The single flipped byte hit no live record a read touched, so only verify saw it. |

Temporary duplication: during a cleaning, the remote holds the old objects
and the new one at once. The peak was 1.20x the pre-cleaning bytes in both
sweeps (8.0 to 9.6 MB, and 40.0 to 48.0 MB) before collect brought them to
0.60x. The duplicate is the live bytes carried. The incumbent's grace keeps it
for 15 minutes.

Focused tests were run on the lab files only (`-tags f36lab`, fault, crash,
reader, damage and proof tests). The full root suite and the authority-race
lane were not run: the engine is unchanged apart from inert hooks.

## Patch status

`patches/lab-hooks.patch` (inert hooks: a remote cleaning policy, usage
capture, an offload override) is lab-only and not proposed for merge.
F36 proposes no engine patch. The economic rule is simple to implement:
replace `MaxLivePercent` for remote stubs with the `cb` inequality, fed from
K, R0 and MinDur in the remote config. Its value depends on the provider's
prices, which ZeroS3 does not know today. Adding them to `REMOTE.json` is a
product decision, so it is listed in IDEAS.md rather than built.

## Limits

- All economics are category 3. No real bucket, no real request latency
  under load, no provider throttling or eventual-consistency behaviour beyond
  the injected faults.
- Prices are US list prices read on 2026-12-15. S3 unit prices came from a
  dated secondary summary because the AWS page renders its tables client side.
- Workloads are synthetic except the two zeros3 histories (40 commits). The
  in-process endpoint stores everything in one local store, so request latency
  plays no part in lifecycle costs.
- One step is one virtual week with maintenance run to convergence. The
  online pass's hourly cadence is emulated by seal bursts, not by time.
- The cb horizon H = 52 weeks and the age-as-remaining-life estimate are
  assumptions. Tail 0/26/52 shows the verdict does not hinge on the tail.
- Crash points are process kills at endpoint request boundaries, not power
  loss, and not points between two local file operations.
- The paused-reader test did not exercise a read from a collected object (see
  above).

## Reproduce

In a disposable worktree of `619728c81`, run `git apply patches/lab-hooks.patch`
and copy `code/zeros3_f36*_test.go` next to `zeros3.go`. Then:

- lifecycle: `go test -tags f36lab -c -o f36.test .`, then
  `F36_BIN=./f36.test F36_JOBS=4 python3 code/run.py < code/scored-jobs.jsonl`
  (the jobs file names its output paths; edit them for your machine). Score
  with `python3 code/analyze.py scored.jsonl aa.jsonl`, and run proofs with
  `python3 code/proof.py scored.jsonl`.
- reads: `code/reads-jobs.jsonl` (needs the DF80 netproxy binary at
  `proxy_bin`), then `python3 code/reads.py reads.jsonl`.
- faults: `go test -tags f36lab -run 'TestF36Fault$|TestF36Crash$|TestF36Reader$|TestF36Damage$|TestF36ProofList|TestF36MultipartLastModified' -v`.
  For the multipart sweep, add `F36_FIX_SIZE=2000000 F36_PART=5242880`.
- real histories: `python3 code/gen_real.py <zeros3 clone> <out>` (revisions in `code/real-revs.txt`).
- category 1: `python3 code/cat1.py` (anonymous HTTPS to a public bucket, read-only).
