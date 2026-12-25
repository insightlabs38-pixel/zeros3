# DF180: pools, or which of several stores keeps what

Contributor slot 1 to DF183, which integrates and runs the gates. Pin research/next 7eb1be48 (DF176-DF179, engine 63c6aa21). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; all stores on one disk, loopback. **Nothing here measures availability or independent failures.** "Atlas" D1-D5 is in no branch; F50, F48, DF38, 119, 141, 142, 156,
158, 163, 166, 167, 178, 179 and the source were used, and CRUSH (SC 2006), Copysets (ATC 2013), Dong et al. on routing for deduplication (FAST 2011), hashing with bounded loads (arXiv 1608.01350), git-annex's location tracking.

## What was missing (cost map)
- Roots have identities that no store gives them, and move by what is missing (DF163, DF179). Nothing knew **which store has which root**, how many copies there should be, or whether a copy can still be read. `transfer` reports what it sent; a chunk that the destination "has" is not read.
- `protect` domains and backups keep one store. A second directory copy holds everything or nothing, and its server cannot serve meanwhile.
- F50's next step was a static map of owners, placed by content. This is that map, for immutable roots; writers and buckets stay where they are.

## What was built (zeros3.go, section 16zk; docs/OPERATIONS.md "Pools")
1. **`zeros3 pool`**: create, add, put, status, where, get, repair, forget, drain, lost, home. Members are known by the ID in their store, with an operator's domain and capacity. No store format, feature or root kind changed.
2. **Placement by lineage**: all generations of a volume, tree or series, or all snapshots of a prefix, on N members in different domains. So each member restores alone and collects alone. The 256 lowest chunk digests of the closure find
   who has the content; a store fuller than the average by over 10% of its capacity gets nothing new; otherwise weighted rendezvous hashing. The choice is recorded, not computed again.
3. **A copy counts once it was read back** at the member (`verify`: snapshots by their readers, volumes and trees by chunk; without what an earlier root there proved). `status` asks by commitment, `-deep` reads everything.
4. **One writer for the catalog**: an object at the home under `If-Match`, copied to all members. A takeover raises an epoch. Plans are recorded before data move, with which roots the pool creates, so interrupted work goes on and `forget` never deletes what a member had before.
5. One endpoint, `POST /_zeros3/v1/pool`. Old versions of the catalog are retired as it changes.

## Results (held out, code/HOLDOUT.md; two rounds; raw/held.jsonl)
Source: 30 roots of SymPy, SQLAlchemy, NetworkX, Matplotlib, Twisted; 441 MB of distinct chunks. **All 30 came back equal in each of the 10 runs**, for pools after the source and a member had been deleted.

| any one device may go | allocated, MB | made in s | everything back in s | |
|---|---|---|---|---|
| `cp` and `verify -deep` | 965-973 | **1.6-2.0** | (is a store) | whole store, stopped |
| domains 1+1 / 2+1 | 1426-1430 / 1190-1195 | 5.7 / 4.8 | 2.9-3.7 / 2.8-3.1 | includes the primary; whole store |
| pool of 2 | 925 | 11.5-12.6 | 7.7-8.4 | online, by root |
| pool of 4, two copies | **927** | 11.1-11.3 | 7.4 | lost member replaced in 6.2 s |
| same, by hash alone | 996 | 12.1-13.1 | 8.1-8.4 | 6.4-7.5 s |

Exact chunk sets, the engine's rule, means over 20 namings of the stores (raw/place_held.txt; stored bytes / distinct bytes, 2.00 is ideal):

| | 4 stores, nearly empty | 4 stores, 60% | 8 stores, 60% | roots hurt by losing 2 of 4 |
|---|---|---|---|---|
| chunks spread by hash (as CRUSH would) | 2.00 | | | **100%** |
| each root by hash | 2.69 | 2.72 | 2.82, 4.9 copies without room | 17% |
| lineage by hash | 2.23 | 2.26 | 2.37 | 17% |
| **lineage by content (built)** | **2.00**, fullest 1.75 of average | 2.15, 1.30 | 2.28, 1.61 | 17% |

- **Overhead over the bare transfer: a third** (10.1 against 7.6 s for 30 roots, one copy; raw/overhead.txt), the proof and the catalog. Most of the rest is the import of manifests, 0.4 s for 6700. Putting everything again: 0.4 s, nothing sent. `status -deep` 2.9 s.
- Catalog: 460 bytes a root. A change with 1000 roots takes 30 ms, with 10 000 240 ms (4.6 MB written to each member; raw/catalog.txt).

**Expectations.** Met: 1, 2 for the lineage hash, 4, 6, 7, the second half of 5. **Missed:** a hash by root was to cost 1.4 times content at 4 stores (1.34; 1.59 at 8); at 60% and 8 stores the fullest had 1.61 times the average, not 1.4; a pool of 4 sent 0.927 of the hash's bytes, not 0.92.

**Negatives.** Counting fullness relative to the average, as in FAST 2011, kept content from nearly empty stores and made placement by content worse than the hash (2.47 against 2.35 on the development set): it is now a part of the capacity.
Copying a directory stays 6-7 times faster if everything may stop and everything is wanted. Domains 2+1 take less than two copies plus a primary would. Members were not made EC groups: a column cannot restore a root alone.

## Limits
- A lineage must fit on one member, and does not move when it grows: skew is reported, `drain` is the only tool against it. Adding a member moves nothing.
- Unreachable is not lost: the operator says `lost`, or `home -unreachable`. If the old home was only cut off, what it recorded meanwhile is dropped from the record (data stay). Not consensus, no failover, no redirected requests.
- Data pass through the client. A catalog change rewrites the catalog. A member that has a later generation cannot take an older one that it lost: `forget` that one, or repair the member from a peer.
- What two pools, or a pool and other users, do to one member is not coordinated beyond "drop only what this pool made". Device identity needs /proc. Loss of a member was a stopped process and a deleted directory; cuts were failed requests, not power loss.

## Checks and handoff
Tests: raw/tests.txt (both storage modes, race detector). Planted defects: all 18 caught at the end, raw/defects.txt; looking for them found two of the engine, both fixed. Real processes, old builds, damage and loss: code/cli.sh, raw/cli.txt. The held-out engine is 38338ca7. The candidate e43cef2f fixes a root
left behind when two that share it are forgotten in one pass, and opening a pool that others keep changing; it verifies in smaller batches, checks the order again when two clients put at once, and notes unfinished drains. It
sends the same bytes in the same time (raw/engines.txt, last line of raw/held.jsonl). No gate was run.
- **Taken:** section 16zk, command `pool`, `/_zeros3/v1/pool`, discovery `pool`, bucket `zeros3-pool`. One row in srcmap.py; its lines and the producer stamp are not regenerated.
- **DF181 (incremental updates):** `poolClient.reconcile` is the one place that brings roots, `poolBases` names what a member proved before. The largest cost left is manifests rewritten for unchanged objects. **DF182 (metadata):** `change` and `spread` are the only writers of the
  catalog; one object per lineage would take the cost of a change from the pool's size to the lineage's. **DF183 (reads, handoff):** `holders(root)` gives reachable verified members, least used first; `poolChoose` is pure. A new kind of root needs cases in `poolLook`, `poolNeeds`, `poolRootAt`.
- Elsewhere: `CaptureVerify` uses `SnapshotView.prove`, `planBundleSnapshotFrame` reads manifests in parallel, `peerReplaySafe` has the new path.
