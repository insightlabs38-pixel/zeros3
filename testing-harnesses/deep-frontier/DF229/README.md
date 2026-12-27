# DF229: pooled roots that members keep, copy between themselves, and vouch for

Contributor slot 2 of DF228-DF231; DF231 integrates and runs the gates. Pin research/next b6d507fd (DF224-DF227). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; all stores on one disk, servers on one interface. **Same host: nothing here is independent hardware.**
Read: section 16zk (DF180 pools), 16zl (DF181 replicas), 16zd transfers, the SigV4 path, DF180/181/183/219 reports; Ceph placement groups and CRUSH
(placement by map, data apart from the monitors' log), XLL (NSDI 2026, why a consensus log should not carry the data), Raft (the log decides, data follow).

## What was missing (cost map on the pin)
- **A pool's copy died with the member's own retention.** Two members, three generations, `retain -keep 1` at both: 2 of 3 roots gone while the
  catalog said verified (raw/custody.txt, real servers; TestDF229Custody). Placement prefers the store that has the content, so the source is often a member.
- **Every byte of every copy passed the client**: read from a holder, written to the member. 280 MB of copies were 562 MB on the client's link.
- **"Placed" was the client's record.** Nothing said, per root, which copies are there now, kept by whom, and proven how long ago, as a decision
  (DF228's, DF231's mode) needs before it calls a generation safe.
- Compared and not taken: rebalancing when members join (policy over the same reconcile; less value than the three above); hierarchical domains (a
  name format); copies as erasure-coded columns (DF180: a column cannot restore a root alone; protection is DF232-235's); keyed witnesses (needs both sides to read everything).

## What was built (section 16zk; no store format, feature or root kind)
1. **Custody.** A member keeps every part of a root that a catalog copy in its `zeros3-pool` bucket records at its store ID and does not mark `drop`:
   `removeRootsIf` (all deletion and retention of volumes and trees) and snapshot deletion refuse it, "kept by pool NAME (ID)"; retention passes over it.
   Derived from the catalogs the members already keep, cached by their ETags: nothing new is written. A drop names its pool (`pool`), so another pool's
   hold answers `kept`; an older client's drop counts no hold, as before. Deleting `zeros3-pool/ID.json` at a member releases that pool's holds there.
2. **Grants and fetch.** The member that is to have a copy brings it itself (`op: fetch`, a job a request starts or follows) from a holder, with a grant
   the client derives from the holder's credentials: access key = claims (holder and member store IDs, parts, bases, expiry), secret = HMAC of the holder's
   secret over it. The holder admits only the discovery, the parts' roots and holds, their snapshots' frames, differences and manifests, and chunks of their
   closure; anything else, presigned URLs, streamed bodies, owner paths and handoffs are refused. Used whenever both servers say `fetch`; `-via-client` and old servers go as before.
3. **Receipts.** `pool eligible ROOT` / `poolClient.eligible(root, PoolRule)`: per copy planned, present, kept (asked now), verified when (`-deep`: now);
   counted only within `-max-age`, at distinct domains and devices. JSON with its own SHA-256.

## Lab (code/lab.sh, raw/lab.jsonl): 3 served stores in a pool (2 copies) + a source, the client behind a forward proxy of MBIT (code/linkproxy.go)
Go 1.27.5's src (163 MB), then with test/ (21 MB), then without cmd/vendor and net/http and with misc/: three tree generations, put one after the other.
Arms rotated, 2 rounds each; 279.5 MB reach the members in every arm, every root whole by `status -deep`. Engine of 309e953f (the candidate
adds only poolDrop's `absent`, off these paths).

| client link | pin (DF227) | `-via-client` | **direct** | client bytes pin / direct | server CPU pin / direct |
|---|---|---|---|---|---|
| no limit | 1.12-1.20 s | 1.14-1.21 s | **0.96-0.97 s** | 564 MB / **0.20 MB** | 2.22 / 2.64-2.73 s |
| 1000 Mbit/s | 5.06-5.13 s | 5.24-5.45 s | **0.91-0.96 s** | 562 MB / 0.20 MB | 2.73-2.90 / 2.48-2.65 s |
| 200 Mbit/s | 17.9-18.7 s | 18.1-18.6 s | **0.99-1.00 s** | 562 MB / 0.20 MB | 3.00-3.06 / 2.61 s |

- Pin and `-via-client` agree within their spread: the old path is unchanged. Requests through the client 250 -> 87. `eligible` after the puts: 0.02 s.
- **Cost:** with no limit the servers use 0.4-0.5 s more CPU (about 20%): the member's transfer goes through its own HTTP handler in process, and the holder
  lists each grant's closure once to check chunks against it (not decomposed). A grant costs the holder a set of the closure's digests while it is used (8 kept).
- Custody on real servers (raw/custody.txt): pin `retain -keep 1` at the members deletes 2 + 2 generations, status "whole 1 of 3"; this engine deletes 0, "whole 3 of 3".

## Proof (raw/tests.txt, raw/defects.txt)
TestDF229Custody (retention, deletion by number, whole, snapshot by API and HTTP, two pools, release by catalog, old-client drop), CustodyRace (retention
beside puts and forgets; under -race it found a drop racing retention, fixed: `absent`), Direct (client bytes, every copy fetched, holder gone, member lost,
repair and get to a fresh store fetched directly, captures restored equal), Grants (7 admitted, 16 refused requests, 5 refused grants, a presigned URL),
Receipt, Interrupted (cut fetches leave no verified copy; the next put sends at most the rest), FuzzDF229Grant. DF180's drain test filters fetches too.

## Limits
- A grant is a bearer secret for an hour: whoever holds it reads those roots at that store. Its claims name the member, which the holder cannot check without
  client certificates. The holder checks chunks against the closure of the parts; a snapshot's catalog (DF182) does not go under a grant: frames and differences do.
- Custody follows the member's copy of the catalog: a member that a pool lost and that comes back keeps holding until its catalog is deleted. Holds do not
  reach owner deletion of buckets' objects, only roots; a held root blocks `owner delete` until the pool forgets it.
- Receipts are evidence of a moment and trust each member's answer about itself. Devices are known only within one running system.
- One host, loopback-like interface; the link model is a proxy, not a WAN. Fetch jobs live in the server's memory: after a restart the next request starts again.

## For DF231 (and DF228, DF230)
- **Taken:** in 16zk, PoolRequest `pool`, `job`, `source`, `workers`; PoolReply `kept`, `fetch`, `running`, `moved`; ops `fetch` (`?op=fetch`) and states `kept`;
  `poolCustody` (Store.poolKeep), `poolHolds`, `poolKeeps`, `poolKeepsSnapshot`, `poolDropping`; `poolGrant`, `mintPoolGrant`, `Server.poolGrantOf`,
  `poolGrantAdmits` (called in ServeHTTP right after the payload check), `signedPayload.grant`; `Server.selfClient`, `selfTransport`, `poolJobs`;
  `poolClient.fetchable`, `fetch`, `forget`, `eligible`, `viaClient`; `PoolRule`, `PoolReceipt`; `rootTransferConfig.noCatalog`; CLI `pool eligible`, `-via-client`, `-max-age`.
- **Seam:** a decision takes `PoolReceipt` (Eligible, Counted, copies with store IDs and proof times, SHA256). DF231's owner scoping of root and bulk routes
  meets `poolGrantAdmits` only in ServeHTTP's order: grants are refused on owner paths before ownRoute.
- Not regenerated: source map lines, producer sums (TestDF45ProducerIdentity fails until then), test costs (raw/tests.txt). **No gate was run**, by assignment.
