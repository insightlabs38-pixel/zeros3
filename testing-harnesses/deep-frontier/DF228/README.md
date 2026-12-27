# DF228: which generations count, agreed by a majority of members

Contributor slot 1 of DF228-DF231. Pin research/next b6d507fd (engine e53ae50c). Candidate 63bbe2d9: zeros3.go f79475dc,
zeros3_df228_test.go cd09b894. KB = 10^3 bytes. The READY commit only adds this report and the state.

## The choice (STATE records it before code)
- **Chosen: a quorum-confirmed register of committed generations** (CASPaxos, Rystsov 2018): one value per name, prepare and
  accept with ballots, a majority of a fixed membership, acceptor state fsynced in each member store, no log, no leader.
- Not chosen: a replicated log or Raft over the journal (a second log beside the journal, as XLL warns, and leader election
  the prompt rules out); more single-home handoff (exists: pool home If-Match, DF180/DF183; correct, but no failover).
- Value: writer store, epoch, committed roots (kind, id, generation, commitment), body. `take`: a new writer at epoch+1, only
  if it holds every committed root (pool `look`). `commit`: only the current writer at its epoch, generations only grow.
- Invariants tested: an acknowledged change is in every later value, versions form one chain, a retried change applies once
  (Recent 32 plus the last change of each proposer), a stale writer's commit never succeeds, damaged state is refused.

## Built (section 16zl2; PROTOCOL "Decisions", OPERATIONS "Decisions")
- `POST /_zeros3/v1/decision` (prepare, accept, peek, state; discovery `decision: 1`; 409 DecisionGroup), files
  `decisions/NAME.zdr` (accepted) and `NAME.zdp` (promise only, so a prepare writes no value). Handoff moves `decisions/`.
- Go `DecisionClient`: Init, Read, Change, Take, Commit; `zeros3 decide init|read|status|take|commit`.
- Costs cut after the first lab: a proposer that just won goes straight to accept (Next ballot), reads end after one peek round
  when a majority agrees (no writes), and answers leave out a value whose digest the client knows.

## Results (raw/lab.jsonl; real `zeros3 serve` processes on one host, 4 vCPU; p50 / p99 ms)
| 3 members | commit | read | sent+received per op |
|---|---|---|---|
| 1 root | 1.26 / 2.15 | 0.37 / 1.46 | 6.3 KB |
| 101 roots | 2.26 / 3.52 | 0.47 / 1.60 | 84.7 KB |
| 1101 roots (value 174 KB) | 10.7 / 14.5 | 1.85 / 4.06 | 869 KB |
| single home PUT If-Match, same value | 1.33 / 7.39 | | |
- One member of 3 killed: commits go on, 10.3 / 12.2 ms. Restarted: up in 11 ms, first change 10.8 ms, all hold the newest.
- Two proposers at once: 11.5 / 28.0 ms, 2 conflicts in 100. Majority killed: refused, outcome reported unknown; back: read 8 ms.
- 5 members: commit 1.7 / 3.2 / 14.0 ms (1 / 101 / 1101 roots); one killed 13.0 ms; two proposers p99 1.6 s (27 conflicts).
- Before the cost cuts: commit 17.9 ms, read 7.0 ms, 847 KB received per op (1101 roots). Steady state: 2 rounds per first
  change, then 1; reads 1 round; per commit each member writes the value once (write amplification = members).
- The lab ran on the decision code of d4e4488a; since then it changed only where the client reads its ask once per round.

## Supplementary assignments
- **Buckets with versions in transactions** (16zq): refusal removed. Rows keep version identities, removals leave delete
  markers (`delete_markers` in the result), copies, moves and restores into a versioned bucket get a version of their own.
  The DF206 refusal of versioned buckets in stages went too. TestDF228Versions; DF196/DF206 tests updated.
- **J2 and root transactions**: replicated roots do touch them. The refusal of trees and volumes in grouped journals is gone;
  recovery of decided root transactions now scans J2 groups. TestDF228Grouped, 4 crash points. No other journal change.
- **Roots in use**: a volume in a writable session takes part (its unflushed layer is applied first, then frozen; the flush log
  of the next generation is staged before the decision; after it the session resumes on the new head; on refusal it rolls
  back, on doubt it fails closed). A tree mounted for writing takes part under the mount's gate (writes wait, the tree is
  saved and restored on refusal, kernel caches are dropped after). Merges and `from` on a root in use stay refused (busy).
  TestDF228Session, SessionCrash (3 points), SessionBeside (writes during), Mount, MountKernel (real FUSE), MountCrash.

## Tests and evidence (raw/)
- tests.txt: focused selection of 74 (12 new tests, the fuzz seeds and neighbours of changed paths), native and G1-retired,
  both pass; new-test seconds listed. race.txt: decision, session, mount, version, J2 and partition tests, clean.
- fuzz.txt: FuzzDF228State 60 s, 152k runs. defects.txt: 13 planted defects, each caught on the frozen candidate.
- Two planted defects first went unseen: a second check of the same majority rule masked them, and the partition test
  refused at once where a real partition is silent. Both checks are now planted, and the test's partition is silent.
- The race detector found two races, both fixed: the client read its ask after a round ended, and the test network's loss
  chances were read without its lock. **No validate.sh gate was run** (assignment).

## Limits
- Fixed membership: a new member set is a new register (IDEAS). Copying `decisions/` would make two acceptors of one.
- Members on one host share failures; the lab shows behaviour, not a deployment. Dueling proposers back off (up to 128 ms).
- A change is one value: its cost grows with the roots it names (174 KB at 1101 roots). Writers are told who decides; a
  replaced writer is fenced at commit, not at its local publish (IDEAS: local fence).

## Handoff to DF229, DF230, DF231
- DF229 decides availability before `take`/`commit` (decisionHolds asks the pool who holds verified copies); DF230 serves
  the decided generation through `DecisionClient.Read` or `decide read`; DF231 composes them.
- Not regenerated: source map lines, rgProducerSource and producer sums, test cost tables. New: section 16zl2, the route
  and its discovery field, `decide`, `decisions/` in handoff, VolumeWriter.sess and FileTree.mount fields.
- Lab: code/df228lab.go.txt (copy to the root, `-tags df228lab`, DF228_BIN, DF228_MEMBERS). Defects: code/defects.py.
