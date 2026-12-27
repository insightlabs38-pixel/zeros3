# DF231: one owner across servers, and the integration of DF228-DF231

Integrator of DF228-DF231, sole gate owner and publisher. Pin research/next b6d507fd (DF224-DF227). Host 4 vCPU, 15 GiB, Go 1.27.5,
loopback; all servers on one host, one disk: **nothing here is independent hardware, and no availability figure is an SLA.** MB = 10^6 bytes.
Used: Raft (the log decides, data follow), Ceph's split of monitors' maps from object data, XLL (NSDI 2026: a consensus log that carries
the data writes it twice), DF180-DF184, DF204-DF206, DF220 and the source.

## The operating contract that the group delivers
Single-owner stores stay the default. The new multi-store mode is: **a generation is committed when DF229's receipt says verified, kept copies exist
at distinct members and DF228's register (CASPaxos over a fixed membership, majority) names it**; readers take the committed generation from any
member that holds it (DF228 `Read`, DF230 followers for buckets); a member takes over as writer only if it holds every committed generation; a stale
writer's commit is refused by the register itself. Data never pass through the register: it holds generation IDs and commitments (XLL's point).
Without a majority nothing is decided and the client says the outcome is unknown; without the copies a commit is not attempted. Writes are not
always available: consistency is chosen. Failover is a request (`decide take`), not automatic.

| guarantee, same host | managed single writer (DF180 home, DF183 handoff) | independent snapshots (DF181 replicas, owner archives) | replicated mode (DF228+DF229) |
|---|---|---|---|
| writer lost | operator says `lost`; what it recorded meanwhile is dropped | back to the last snapshot sent | another member takes over with every committed generation |
| commit cost | one If-Match PUT, 1.33 / 7.39 ms p50/p99 (DF228 lab) | nothing until the next send | 1.26 / 2.15 ms, 6.3 KB, 3 members, 1 root (DF228 lab) |
| copies | client pushes, 2x the bytes over its link | per capture | members fetch from holders: 0.20 MB through the client for 279.5 MB copied (DF229) |
| stale writer | fenced as far as members are asked | n/a | refused by the register wherever it runs |

## DF231's own slice: one owner across servers (zeros3.go 16zn; OPERATIONS "Owners")
A tenant whose address is its owner's prefix (DF184) could not move, check, mend or stage a volume or tree: /root, /root/check, /root/mend, the bulk
chunk paths and /stage were refused there, since each answers by digest. Now they are served by **possession** (`ownHad`, DF220's rule extended to map
nodes and chunks): an owner has had the closure of its own generations that the process looked at, and what it uploaded. Presence in the import walk
(`rootMissing`), negotiate, fetch and mend go by it; content the store holds for others is named missing, sent again, stored once. New roots are claimed
for the owner before anything is stored; another's root is not to be had. Stages below the prefix are the owner's when their bucket is (supplementary
DF231: owner-scoped transaction, staging and typed-root interfaces; DF204 root transactions were already served).
- Lab (code/lab.sh, raw/lab.txt; zeros3 at a2580d87 then b6d507fd, 207 MB, 11,345 files; B already holds generation 1 for others; 3 interleaved
  rounds; exports diff -r git archive): store's address **8.6 MB**, owner's prefix **206.95 MB** for generation 1 (the price of not learning what B
  holds), 0.12-0.14 s vs 0.49-0.58 s; generation 2 equal in both, **8.68 MB, 416 chunks, 0.13-0.15 s**.

## Integration (one tree; allocations)
Merged DF229_READY 58bfdf4a (16zk custody, grants, receipts), DF230_READY c1eacd5e (16zl3 followers), DF228_READY 974402e7 (16zl2 decisions). DF228 and
DF230 added sections at the same place and both a line to handoffKnown: both kept whole, each section verified byte-equal to its branch. DF229's grants
are refused on owner paths before ownRoute, so they do not meet `ownChunks`. DF228 removed DF206's refusal of versioned buckets beside DF231's owner
change in stageCreate: both kept. Regenerated once on the combined tree: source map (a 16zl2 row; toc_check 133 and 40 PASS), producer source,
26 test costs (-add-costs; unknown 292 of 3732 test functions, 7.8%).
- **Interaction found:** pool copies are made at a store's own address, so a copy has no owner at the member; after a takeover the operator adopts
  it (`owner adopt`). A member whose head is an unacknowledged generation cannot be set back (a head is not deleted): it drops its copy and fetches
  the committed one, which below the owner's prefix is DF231's transfer. Both are in the composed test and the limits.

## Supplementary outcomes (whole group)
- DF228 versioned buckets in transactions: done by DF228 (version IDs, delete markers; stages too), TestDF228Versions. J2 with root transactions:
  refusal removed, recovery scans J2 groups, TestDF228Grouped. Active writable roots: volume sessions and writable mounts take part through a barrier,
  flush and generation fence (TestDF228Session*, TestDF228Mount*). Reviewed, run on the combined tree (raw/tests.txt).
- DF230 versioning and lifecycle in replication and follower initialization: carried by scope histories and followers (TestDF230Settings);
  archives, bundles, DF181 snapshots and owner detach still drop them (DF234's).
- DF231 owner scope: above.

## Proof and gates (raw/tests.txt, raw/defects.txt, raw/gate.txt)
`TestDF231OwnerTransfer` (normal; small nodes with cut answers; retire-all; race): adverse store content, a rival owner refused by root, digest,
check, mend and stage, an import cut mid-way then a restart (nothing advertised, resumed exactly), volume, fork, stage committed and sent back.
14 of 14 planted defects caught. `TestDF231GroupMemberLoss`: three servers, owner's tree, pool copies kept at two, receipt, register commit, writer
lost, take by the holder, exact bytes at both, stale commit refused, rejoin, retention under a reader, owner archive restored into a fourth store.

Gates on candidate 9f5c2e63 (raw/gate.txt): fast run 1 on 93e95885 **failed** on TestDF209ChangesOfOwners (it asserted the old refusal of
owners' checkouts; test repaired, no source change); then **fast PASS** (3013 pass, 292 skip, 0 failing, 201 s) and **authority PASS** (retired 3498
pass, native 114 pass, 0 failing, 1020 s), once each, in order.

## Limits
Snapshots, pools, replicas, follow and `replicate` stay refused below an owner's prefix; possession is per process. Membership of a register is fixed;
a copied acceptor directory breaks it (DF228). Same host only.
