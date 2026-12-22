# F48: verified multi-store ownership, durable generations and controlled recovery

Pin research/next 7d140c33 (DF128-DF131, engine blob ed6336f9, partially qualified: fast pass, authority exit 1 with
test-only fixes). Candidate = pin + patches/0001-0005 (engine blob 74171fe1, +650 lines engine, +545 lines tests).
Plan frozen in FROZEN.md before any held-out store existed. Lab: separate store directories and processes on one host,
loopback only; nothing here is an independent failure domain.

**Verdict.** Portable exact generations already exist and need no new mechanism: snapshot bundles (full, delta,
changes-only) shipped every authentic and synthetic generation exactly (H4 pass, 0.05 to 0.5 s per generation) and give
independent read-only historical copies. The gaps are in *ownership*: (1) a defect, fixed: a superseded managed remote
owner still offloaded, and the new owner's collector then deleted the object, losing an acknowledged write on the old
store (raw/probe); (2) a missing seam, built: a local store's writer could only move by stop, `cp -a`, start, with no
proof of exactness, no fence on the old directory and no record of who took over. `zeros3 handoff` adds that. No
consensus, no new transport, no format change for ordinary stores.

## Contract map (what holds today, measured or tested)
| contract | mechanism | guarantee | gap |
|---|---|---|---|
| one writer + portable generations | snapshot + bundle export/import | exact, atomic install (descriptor last), base bound by id+SHA | importer is offline; no receipt back to the source |
| read-only historical copy | imported snapshots; sealed source | exact and independently readable | not an S3 bucket view |
| live namespace copy | `replicate -recursive -incremental -mirror` | exact current bucket | no pinned generation; versions pile up (B 2.9x A on curl) |
| managed remote owner change | DF38/DF119 backup + owner restore | registry epoch fences collection | offload was not fenced (fixed, 0001) |
| planned local writer change | none before F48 | operator discipline | fixed by handoff (0003) |
| automatic failover / multiwriter | none | none | needs replicated metadata; not justified by any measured need here |

## Candidate
- **0001 fenced offload.** Offload reads the registry before uploading and again after the verified read-back, before
  any local pack becomes a stub. Cost: one registry GET per call plus one per object (6 packs: the report's counter, which starts after the first
  read, shows 12 -> 18 GETs; a few KB each). Tests
  fail on the pin, pass on the candidate (raw/tests/f48-offload-fence-*.txt).
- **0003 handoff.** `seal` captures the stopped store into an image (DF119 capture: every file hashed into an
  INVENTORY), then writes the source's HANDOFF.json (commit point) and the store feature `handoff`. A sealed source
  opens with a poisoned journal (every namespace write fails), serves read-only, and older builds refuse it. `adopt`
  copies (or, with `-move`, verifies in place and moves) the image against the inventory, resumably, claims the
  source's record under its HANDOFF.lock, and renames the new store in last. `-source-unavailable` adopts unconfirmed.
  `cancel` lifts an unadopted seal only when the operator states none was adopted. Remote-backed stores are refused
  (they move with the DF38 owner restore, which also moves bucket protection).

## Held-out results (raw/ho/score.txt; curl, nginx; ho-syn is SYNTHETIC; 3 rotated rounds)
| hypothesis | result |
|---|---|
| H1 exactness | PASS, 54/54 trials: deep-clean, oracle-exact, journals byte-identical (logical arm: bucket exact) |
| H2 fence | PASS, 18/18: the pin binary refuses every sealed source |
| H3 cost (largest store, syn 320 MB) | FAIL as frozen: sealmove/managed 0.55, sealmove/cpdeep 0.67 (bar 0.6), seal/managed 0.79 (bar 0.75), writes 0.50. On curl (largest authentic) all bars pass: 0.50, 0.51, 0.61 |
| H4 shipping | PASS: every step exact for full, delta, changes, replicate; changes <= delta on all three |
| H5 repair from the sealed source | PASS 9/9 (DF120 path), but slow: 7.4 s for a 12 MB pack holding 21,931 manifests (curl) |

Median wall seconds, held-out (cp has no proof and no fence):
| store | cp | cp + verify -deep | DF119 managed | seal + adopt | seal + adopt -move | logical promotion |
|---|---|---|---|---|---|---|
| curl (139 MB) | 0.06 | 1.16 | 1.20 | 0.73 | 0.60 | 0.86 |
| nginx (27 MB) | 0.02 | 0.27 | 0.29 | 0.22 | 0.19 | 0.23 |
| syn (320 MB) | 0.11 | 1.32 | 1.62 | 1.27 | 0.89 | 0.67 |
Seal and copy writes 2x the store (an image survives); `-move` writes it once and keeps no image. Logical promotion
(delta bundle + import + DF121 batch restore) moves 16-20 MB but only current objects: history, version ids and
uploads stay behind, so it is a read-replica promotion, not an owner handoff.

Dev finding kept: seal first ran the logical reachability scan that DF119 backup create runs (60% of seal time on the
148 MB dev store). A handoff needs no live-set gate (no remote collection depends on it); exactness rests on the hashed
inventory. Negative (dev, raw/dev/repair-ab-zs3.jsonl): batching the fsyncs of repaired manifests saved nothing; peer
repair CPU is scans plus the final deep verify (12-17 CPU-s), so it was reverted.

## Model (code/handoff_model.py, raw/model.txt; a design check over 21 to 15,400 interleavings, not a proof)
With a restart of the old process, `stop; cp; start` loses an acknowledged write in 82/140 single-move orders and is
split-brain in all of them; handoff loses none and has no split brain. A mistaken second move is split-brain in every
incumbent order, never with a reachable source (20/20 real concurrent adopts left exactly one store), and in every
order with `-source-unavailable`: the documented limit of one lock domain per store.

## Comparators (read for this audit)
RBD exclusive lock breaks a dead owner's lock only after blocklisting it at the OSDs (storage-level fencing); handoff
is the single-host analogue (journal poison + feature fence), without a monitor. RIFL keeps a durable completion record
written atomically with the operation (+0.53 us median); DF121's completion table is memory-only, so a restart turns
in-flight batches into "outcome unknown" (roadmap R-3). etcd linearizable reads go through Raft and leases expire by
TTL; a lease alone is not a fence, revisions are. Raft adds joint-consensus membership, snapshot install at an index and
client serials: needed only for automatic failover, which nothing here demands.

## Roadmap (falsifiable)
1. Adopt 0001 now (defect). Falsifier: any test where a superseded owner stubs a pack.
2. Adopt 0003 as the documented planned-move path; `-move` default when image and destination share a file system.
3. R-3 durable namespace-batch receipts (RIFL-style record in the group's journal frame). Falsifier: restart between
   commit and reply still answers "unknown".
4. Bulk manifest fetch for repair (DF120 IDEAS): repair, not transfer, is now the slow recovery path.
5. Online bundle import for a serving read replica; pre-copy (rehearsal) seal to cut downtime to the changed files.
6. Replicated metadata only after a measured need for automatic failover, on real separate hosts.
Before any multi-host claim: separate machines and disks, real network loss, power-cut (not process-kill) tests.

## Limits
One host, one file system, page cache warm; process kills and in-process panics, not power loss. Three rounds.
Handoff exclusion holds only while the source is reachable. No final DF gates were run. Patches need the usual
integration checks; 0005 already regenerates the source map and rgProducerSource.

Layout: code/ (lab test, ship.py, handoff_bench.py, repair_ab.py, score.py, model, generators), raw/ (dev, ho, tests,
probe, model), patches/ (git am on 7d140c33), FROZEN.md, IDEAS.md, STATE.md.
