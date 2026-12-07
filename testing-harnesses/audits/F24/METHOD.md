# F24 method

## Question

Does zeros3 at a43758fb keep every acknowledged object and every protected root through compound failures,
recover predictably, and keep recovery and resource use bounded as a store grows (prompt section 7)?

## Stages actually completed

| stage | done | where |
|---|---|---|
| Source trace and gap analysis | yes: journal append/watermark, open/replay/quarantine, seal, checkpoint, pack publication, maintenance pass and retire set, space gate, remote offload/recall/collect/registry/backup/takeover, request dispatch | TRANSITIONS.tsv, FAILURE_MODEL.md |
| Inexpensive falsification | yes: directed cuts and damage per domain (D1-D4), cost by size (D7) | raw/d*, FAULT_MATRIX.tsv |
| Independent confirmation on fresh sequences | yes: holdout frozen in 711cd5fd (13:03:48Z) before any holdout run; H1-H7 and five mutants | HOLDOUT.md |
| Correctness patch | yes: F24-001 with regression test, validated on the pinned tree | patches/ |
| Recovery-architecture prototype | no: measurements and ideas only (IDEAS F24-I001..I004) | RECOVERY_COST.tsv |
| Real media, provider, replication, SDK replay | no | exclusions below |

## Oracle

`code/f24c` is a separate Go client. It signs every request (SigV4), records each mutation with its response
class (acknowledged, refused, unknown), body SHA-256 and version history in a JSONL ledger outside the store,
and its `check` mode compares the reopened store with the ledger: every current key and a random range per key
byte for byte, history rows per key and the listing; `-prior` seeds the copy-source states of a base
ledger. An unknown operation may be present or absent but never wrong. After recovery `verify -deep` must be
clean, and damage must be refused explicitly. The remote harness additionally lists the backend directly to
count referenced, orphan and multipart objects, and restores every protected backup into a new directory and
checks it with the same ledger.

## Fault injection

See FAILURE_MODEL.md. Cuts are counted in one global syscall order across threads (`code/f24cut`) and each
row records the boundary it reached; a cut that was never reached is recorded as such, not as a pass. The
power-loss model follows the persistence-subset idea of ALICE (Pillai et al., "All File Systems Are Not
Created Equal", OSDI 2014, https://www.usenix.org/conference/osdi14/technical-sessions/presentation/pillai),
reduced to append-only files and directory renames; it is a model, not a device test. Disk-full runs use a
real tmpfs in a private mount namespace. Mutants follow mutation-adequacy practice: each removes one guard,
barrier or identity check, and a lane that cannot tell the mutant apart is a harness gap.

## Scale and timing

Stores of 10^4, 10^5 and 10^6 small objects built through real signed PUTs. Timings come from one run per
size on a shared 4-vCPU, 15 GiB VM (kernel 6.18), page cache warm, while other F24 lanes (Domain 3 remote
cases) ran at the same time during part of D7: treat the wall times as indicative (no variance claimed);
peak RSS and bytes read are less sensitive. Cold-cache runs were not done (dropping host caches is not
allowed here).

## Safety of the experiments

Scratch stores only, under the session's own directory; private tmpfs for disk-full; per-child prlimit;
spawned PIDs only; loopback endpoints only; no credentials beyond generated test keys; mutants built and run
only in disposable worktrees and scratch stores; the host disk was never filled (one H3b run hit the
session's scratch quota, recorded and rechecked).

## Superseded receipts

Kept under raw/superseded/ and marked in FAULT_MATRIX.tsv: d1s v1 (oracle lacked `-prior`, false
ack_without_source), d2 reader v1 (stale ledger, range regeneration), d3f mpu v1, H4 v1 (no prune, gc freed
nothing), H3b disk-full run (host scratch quota). DECISIONS.md gives the reason for each.

## Exclusions (NOT RUN)

Replication (`zeros3 replicate`) faults; real SDK replay of F24-001 (boto3 not installed, no package installs
made); real power loss and media; device-mapper or loop filesystems (no privilege); cgroup memory limits;
Retry-After handling and slow-loris clients; concurrent takeover; deep-verify prefetch cache poisoning;
foreground head-of-line; cold page cache; 10^7 objects; P3 pipelined offload (not in the baseline); full Q1
root/authority integration suites (integrator's gate).
