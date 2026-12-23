# F50: distributed metadata authority and partitioned immutable storage

Pin research/next f668c4923 (DF140-DF143 integrated; fast and authority pass on 69051abf; engine blob 3d05fc61). Candidate =
pin + patches/0001-0003 (engine blob 0993191b; +261 engine lines, +338 test lines). Plan frozen in FROZEN.md before any
held-out data existed. One 4-core VM, loopback, separate processes and directories: nothing here is a distributed or
independent-failure-domain result, and no consensus protocol was built.

**Verdict.** Do not start a replicated metadata log. ZeroS3's ordering needs are already scoped: every journal record names
one bucket (prune batches several, with no cross-bucket atomicity), snapshots are per bucket/prefix, volumes have their own
generation chains. What is store-wide is content (dedup, delta bases), reachability and physical placement, not order. So
the next topology is **bucket-scoped single-writer owners (one store each) behind a static, explicit bucket map, placed by
content affinity, moved with DF142 handoff, protected by DF38/DF119 backups** - every part exists. The measured costs that
decide it: a hash bucket map duplicates 27.5% of unique content over 4 owners on branch histories (0% on unrelated tenants),
a sketch-planned affine map 11.4%; a replicated reference log would replicate the 34-40% of a settled small-object store, because
journal plus manifests are that large. One native gap was real and is closed by the candidate: **snapshot groups**, several
scopes at one journal position (separate per-bucket snapshots showed a state that never existed in 32.2% of pairs).

## Held-out results (raw/ho; medians of 3 interleaved rounds; 93 sweep runs, every acknowledged write read back exactly)
| hypothesis (FROZEN.md) | result |
|---|---|
| H1 one host: p4 CPU/op >= 1.2x p1 on small; p4 ops/s <= 1.05x p1 everywhere | FAIL as frozen: CPU 1.92x and 2.38x (pass); ops/s 0.58-0.94, but 1.04 large and 1.19 tenants, where p1-vs-p1aa A/A was 16% |
| H2 logs: ref B/op <= 5% of payload; ref >= 70% of p1 ops/s (uniform, branches); payload <= ref | FAIL on one bar: 1.6-3.8% (pass); 0.76 uniform, **0.67 branches**; payload/ref 0.52-0.99 (pass) |
| H3 chunk oracle: hash P4 >= 10%, affine <= 0.5x hash; tenants <= 1% | PASS: 27.5%, affine 11.4% (0.41x; exact plan 8.3%); tenants 0.0% |
| H4 settled bytes: p4aff <= p4; p4 >= 1.1x p1 | FAIL on one bar: p4aff 49.7 MB vs p4 60.8 (pass); p4/p1 1.01 (fail, see below) |
| H5 snapshot groups 0 inconsistent of >= 1000 | PASS: 0/3,230; separate snapshots 1,041/3,234 (32.2%) |
| H6 recovery (P4, branches): exact; others >= 50% of rate; cuts exact | PASS: kill outage 1.18 s, move 0.32 s, follower loss 0; others ran 1.3-1.6x faster; cuts 10,678/10,678 both ways |

| workload (P1 = one owner) | ops/s p1 / p2 / p4 / p1ref / p1pay | p50 ms p1 / p4 / p1ref / p1pay | CPU ms/op p1 / p4 | log B/op ref / pay |
|---|---|---|---|---|
| small uniform (SYNTHETIC 4 KiB) | 12530 / 11095 / 8640 / 9528 / 6350 | 2.00 / 2.68 / 2.73 / 4.32 | 0.129 / 0.247 | 157 / 4113 |
| small zipf 1.2 (SYNTHETIC) | 13272 / 9581 / 7660 / 7118 / 7021 | 1.87 / 3.06 / 3.73 / 3.86 | 0.116 / 0.276 | 157 / 4113 |
| large 16 MiB (SYNTHETIC) | 29 / 30 / 31 / 26 / 13 (MB/s 495 / 503 / 514 / 431 / 222) | 636 / 539 / 841 / 1789 | 70 / 72 | 161 / 16.8 M |
| branches (redis 5 + nginx 4, 85,411 versions) | 10341 / 12154 / 9683 / 6964 / 6100 (p4aff 12217) | 2.33 / 2.04 / 3.10 / 4.07 | 0.161 / 0.158 | 189 / 11759 |
| tenants (redis, nginx, curl, 57,542) | 10886 / 12256 / 12939 / 7514 / 5846 | 1.95 / 1.85 / 3.45 / 4.26 | 0.142 / 0.121 | 185 / 7210 |

- **One host gains nothing from partitioning small writes**: group commit in one owner amortizes better than four owners
  sharing four cores and one disk (USL contention; perf-book ch. 13.2). Separate hosts would add capacity; not measured.
- **Reference log vs payload log** (fixed leader, majority of 3, fsync each; a cost floor, not consensus): 157-189 B per write,
  but sequential after the engine commit it costs 13-46% of ops/s and +0.7-1.9 ms p50 on small writes on loopback. Logging bodies (the XLL
  anti-pattern) halves large-object throughput and writes the payload three times. etcd's default ReadIndex adds a quorum
  round to each strong read as well (read_only.go, committedEntryInCurrentTerm); a single owner serves reads from memory.
- **Metadata is not small here**: on the branch store journal 151 B and manifests 95 B per version, 21 of 52.7 MB settled
  (tenants 34%). A replicated metadata plane triples that, not a rounding error.
- **Settled bytes are layout-bound** (raw/ho/posthoc-layout.jsonl, post hoc): identical inputs settle 14-15% apart across
  rounds; packed stored bytes are p1 26.1, p4 34.4 (+32%, the dedup loss), p4aff 23.7 MB (better than one store, which
  interleaves unrelated projects in its packs). Use the chunk oracle for duplication, not allocated totals.

## Candidate: snapshot groups (patches/0001-0003, `git am` on f668c4923)
0001: `POST /_zeros3/v1/snapshot/create-group` (1-1024 scopes) captures every scope under commitMu and mu (the namespace is
then exactly the journal prefix, as nsFreeze relies on), publishes one ordinary snapshot per scope (one directory fsync),
removes written members on failure, and returns `store_id` and `journal_seq`; discovery announces `snapshot_group`;
`zeros3 snapshot create` with several URIs asks for a group and refuses servers that do not announce it. No stored format
change; members are ordinary snapshots (bundles, GC roots, restore unchanged). 0002: 6 tests (exact journal position under a
cross-bucket writer, prefix scopes, refusals, crash between members, failed publication, discovery). Removing commitMu makes
the position test fail (mutation check). 0003: source map and rgProducerSource. Tests (raw/tests): new 6/6 normal, retire-all
and race; 136 neighbours pass on pin and candidate; one retire-all failure (TestAuthoritySimilarityUsesScopedAlias...) is
identical on the pin. Pin vs candidate A/A on dev small writes: 12386 vs 11667 ops/s, ranges overlapping. Limits: a group
is atomic in capture, not in publication (a crash can leave whole members; the reply is the commit); the cut pause across
owners was 16.7 vs 17.8 ms with or without groups (publication fsyncs dominate), so groups help consistency, not pause.

## Architecture alternatives (evidence -> decision)
| family | evidence | decision |
|---|---|---|
| one owner + DF142 handoff + DF119 backups (baseline) | strongest on one host; exact moves 0.32 s outage | keep as default |
| static bucket map, owner per partition, content-affine placement | 0% dup for tenants, 8-11% affine vs 27.5% hash; partition faults isolated | next step, needs a catalog |
| shared immutable data plane across owners (cross-store CAS + distributed GC) | saves at most the 8-11% affine residue | rejected now: cost of cross-owner collection exceeds it |
| replicated reference log (Raft-like) | 13-46% fewer writes/s, 3x the 34-40% metadata share, quorum reads | only for a measured need for automatic failover |
| full-payload log | 2x slower large writes, 3x payload | rejected |
| key-hash partitioning | same dup as bucket hash, breaks bucket snapshots and listing | rejected |

## Adoption barriers and staged path
1. Land 0001-0003 (no format change). 2. A partition catalog: buckets -> owner store, epoch per entry, kept in a managed
registry object (DF38 conditional write) so a router fails closed on a stale map; cuts across owners = barrier + one group
per owner + the catalog epoch (lab code/lab/main.go `-cut-at`). 3. **Bucket move with history** is missing: handoff moves a
whole store, bundles carry current snapshots, replicate drops versions; so a map change today moves whole stores only.
4. Affinity planning from owner-published sketches (bottom-256 over chunk digests; plans equal the exact ones on dev, 11.4 vs
8.3% held out). 5. Only then, on real separate hosts with an independent qualification, consider replicated metadata.
Falsifiers: an affine map duplicating more than hash; a workload where cross-bucket atomic writes are required; a measured
need for failover faster than a 0.3-1.2 s handoff or restart.

## Limits
One VM, loopback, page cache warm, SIGKILL not power loss, no network faults, no second host, no remote provider. The log
arms have a fixed leader (no election, terms or membership). Small/large workloads are synthetic; histories are authentic
(inputs in raw/ho/inputs-revs.txt, not in the repo). Final DF gates, broad race and full qualify were not run (out of scope).
perf-book has no `chapters` branch; ch. 2.4 and 13.2 were read from main. Layout: code/ (lab client, drivers, planner,
engine lab tests as .txt, run_tests.sh), raw/ (dev, ho, tests, provenance), patches/, FROZEN.md, IDEAS.md, STATE.md.
