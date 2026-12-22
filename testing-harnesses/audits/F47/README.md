# F47: closure-aware erasure, placement and verified recovery economics

Pin research/next 16e2c009 (engine blob ca0edac9). Candidate: `zeros3 protect`, per-pack systematic Reed-Solomon
"protection sets" (patches/0001 engine section 16j, +1953 lines; patches/0002 seven focused tests). Plan frozen in
FROZEN.md before any held-out build. Exact = pin `verify -deep` ok and every live root read back equal to the oracle.

**Verdict.** Adopt the new code, not a closure policy. Domain-mode sets give peerless recovery of lost packs and of a
lost domain at (k+m)/k of pack bytes, exact in 150/150 held-out loss trials, 1.0 to 5.7x faster than the whole-copy
incumbent. For one failure a copy is cheaper (1.0 vs 1.5); the code pays at two or more (D6k4m2 survives the store
plus any 2 of 6 domains at 1.5, copies need 3.0). Local mode at 12.6% beats the ZSPAR1 sidecar only on stores with large packs; with frozen k=8 it loses on
small-pack stores (H2 fails). Post-hoc, 4+2 columns at 0.50 overhead match or beat ZSPAR1 (0.72 to 0.78 there) in every
cell. Neither code covers metadata (journal, snapshots, authority logs, loose bodies: 0.1 to 15% of bytes, 98% under
G1 retire-all), so peer repair and managed backup stay. Closure-grouped placement adds nothing; closure-weighted repair
order wins everywhere and the candidate ships its proxy (records per byte).

## Map (raw/map, raw/ho/map-ho.jsonl)
Today only sealed packs have any code (ZSPAR1, manual CLI, one XOR per 8 MiB stripe with a >= 1 MiB block, so 20%
to 31% on large-pack stores and 72 to 78% on small-pack ones). Manifests are all inline in packs; the journal, snapshot
files and authority-log groups are single points (one group = every root on luaauth/zlibauth); remote packs and
loose files are outside every code. A lost pack costs a median 1 to 1030 roots; the worst pack holds 10% to 100% of all roots.

## Candidate (ZSPS1)
Pack split into k contiguous columns, m Cauchy RS parity columns over GF(2^8) (MDS checked exhaustively against an
independent reference), every 64 KiB slice SHA-256'd in a sealed catalog. Repair rebuilds only bad slices from
verified helpers, refuses a helper that fails its hash (test), stages, re-verifies the whole pack, then publishes;
CLI repair ends with a full deep verify. Lost packs are rebuilt in order of live digests per byte. Sets are kept by
online maintenance (256 MiB per pass), retired only after their live records are protected again, and reseated after
a domain is replaced (tests). `protect status` reports uncovered metadata, loose and remote bytes.

## Held-out results (raw/ho; 5 seeds per cell)
| hypothesis (frozen bar) | result |
|---|---|
| H1 L8m1 <= 0.13 of pack bytes; ZSPAR1 >= 0.20 below 8 MiB median pack | PASS: 0.1256 to 0.1261; ZSPAR1 0.20 to 0.78 |
| H2 L8m1 >= ZSPAR1 every cell; L8m2 >= L8m1, exact on sec8/burst64/burst256 | FAIL: L8m1 behind in 7 of 25 cells (small packs, 256 KiB bursts); L8m2 >= L8m1 everywhere but 4/5, 2/5, 3/5 in 5 cells |
| H3 64 KiB slices read <= 0.25x whole-column helpers (sec8) | FAIL: pg 0.08, syn 0.03; libuv 0.35, libuvdb 0.56, zlib 0.69 (columns of a few slices) |
| H4 D3k2m1/D4k2m2/D6k4m2 exact on every lose1 and loseall+dom; overhead within 5% of (k+m)/k | PASS: 150/150; 1.502 to 1.507 and 2.004 to 2.005 |
| H5 L8m1 set writes <= 0.2x copy writes; protect I/O < 27.9 per final byte | PASS: 0.135 to 0.142x; I/O 2.4 to 13.3 (D4k2m2 libuv max) |
| H6 fanin+1 beats every random+1 and largest+1; closure-weighted order beats id | FAIL on libuv (1340 vs 1328); wins pg 6832 vs >= 9981, syn, libuvdb; repair order PASS on all 6 |
| H7 no PROTECT.json: same focused suites as the pin | PASS: 233 shared tests pass on both, plus 7 F47 tests; retire-all and -race lanes pass |

Post-hoc (not frozen, raw/ho/trials-posthoc-*): exact counts per arm, overhead in brackets.
| store | ZSPAR1 | L8m1 (0.13) | L8m2 (0.25) | L8m1 4 KiB slices | L2m1 (0.50) | L4m2 (0.50) |
|---|---|---|---|---|---|---|
| libuv (ZSPAR1 0.72) | 11/25 | 6/25 | 13/25 | 8/25 | 21/25 | 25/25 |
| zlib (0.77) | 8/25 | 4/25 | 14/25 | 9/25 | 13/25 | 15/25 |
| libuvdb (0.78) | 11/25 | 5/25 | 12/25 | 10/25 | 16/25 | 18/25 |
| pg (0.20) | 11/25 | 12/25 | 24/25 | 16/25 | 23/25 | 25/25 |
| syn (0.24) | 15/25 | 19/25 | 23/25 | 20/25 | 25/25 | 25/25 |
Bursts must stay inside m columns, so small packs need fewer, longer columns; finer slices help sectors only.

Placement and repair order (labelled model over real closures, every failure set at f = m+1; raw/ho/placement-ho-*):
one extra column on the highest fan-in packs (+4 to 5% bytes) cut mean roots lost at n=8 k=4 m=2 from 13079 to 6832
on pg (random +1: 9981 to 12058) and won on syn and libuvdb, but not on libuv (1340 vs 1328). Grouping a closure's
packs into one copyset left the mean unchanged and doubled the worst case (pg max 31473 vs 18712). Rebuilding lost
packs in closure-weighted order cut exposure against id order on every store (pg 0.126 vs 0.326); the shipped proxy,
records per byte, came within 0.02 except libuvdb (0.343 vs 0.245).

Repair wall seconds (median, repair plus full deep verify; peer = DF120 procedure):
| store | lose1 D4k2m2 / peer | loseall+dom D4k2m2 / peer | sec8 L8m2 / peer | max RSS MB D4k2m2 / peer |
|---|---|---|---|---|
| libuv | 0.12 / 0.45 | 0.25 / 1.43 | 0.17 / 0.96 | 30 / 33 |
| zlib | 0.13 / 0.28 | 0.18 / 0.74 | 0.16 / 0.30 | 33 / 37 |
| libuvdb | 0.11 / 0.18 | 0.26 / 0.26 | 0.19 / 0.29 | 23 / 27 |
| pg | 1.15 / 1.84 | 2.27 / 5.79 | 1.31 / 4.13 | 73 / 92 |
| syn | 2.12 / 2.18 | 5.58 / 6.04 | 2.43 / 3.02 | 47 / 66 |
Helper reads: lose1 1.2 to 5.7 MB; loseall+dom about 1.2x the pack bytes rebuilt; the peer arm reads a full copy.
Lifecycle (raw/ho/life-ho.jsonl, sets kept by online maintenance from step 0): no deferred pass, no orphan kept,
every pack covered at the end, deep verify clean; encoded bytes 1.07 to 1.13x pack bytes born (cause not isolated).
Encode 272 MB/s per core (SHA-256 54%); online build A/B within A/A spread (pin 9.9 to 12.6 s, candidate 10.0 to 11.9).

## Decision matrix
| arm | extra bytes | exact recovery class | limits |
|---|---|---|---|
| none | 0 | nothing | any damaged pack byte loses roots |
| ZSPAR1 sidecar (today) | 0.20 to 0.78 of packs | one bad 1 MiB block per 8 MiB stripe | manual only; no pack loss; small packs pay up to 0.78 |
| L8m1 / L8m2 local sets | 0.126 / 0.251 | up to m bad columns per 64 KiB slice row | same device; no pack loss; bursts wider than a column on small packs |
| L4m2 local (post-hoc) | 0.50 | as above, columns 2x longer | matched or beat ZSPAR1 in every held-out cell |
| D(k,m) domain sets | (k+m)/k of packs (1.5 to 2.0) | any m domains, any lost packs, a lost domain | metadata, loose and remote bytes uncovered |
| DF120 peer repair | a full copy (1.0) | anything the copy holds, metadata included | copy must be current; 1.0 to 5.7x slower |
| DF119 managed backup | a generation | the backup point | loses writes since the last generation |

## Next DF
Improve native protection with these sets, not ZSPAR1: per-pack k chosen from pack size (k so a column holds >= 256 KiB,
2 <= k <= 8, m = 2), domain mode where a second failure domain exists, density repair order. Keep DF120 peer repair
and DF119 backup for metadata and beyond-tolerance damage. Do not adopt closure-grouped placement.

## Limits
Domains are directories on one disk: cross-domain results show the mechanism, not availability. Placement is a
labelled model with exhaustive failure sets. Post-hoc arms were not frozen. ho-syn and syndev are SYNTHETIC.
Five seeds per cell. Encoding reads each pack twice (verify, then encode). No final DF gates were run.
