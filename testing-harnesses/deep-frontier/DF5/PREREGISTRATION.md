# DF5 preregistration

Baseline `9f0d4513e5d8d542c605423b884a98c9cadfe1e0`.
DF3 makes authority and pack placement heterogeneous. A live manifest may
point to a representation whose basis records and native components outlive
their original names. DF4 added an opt-in verified read cache. Its
invalidation generation participates in verification and repair. The
repair discovery and acceptance paths must read canonical store records
and prove the durable result independently of serving caches.

## Mechanisms and comparisons

1. Reproduce generic digest repair for physically relocated and pruned GF2,
   GF7 dense, and GF7 relative closures. Compare peers with identical exact
   components, a different representation of the exact body and no matching
   source. Record whether each attempt restored the requested digest,
   recovered the exact logical object via another representation, or left an
   unresolved finding. A return without an operational error supplies no
   proof of repair. The existing DF0 receipt found one missing frame that
   generic repair did not restore. GF8 recovered through a named signed
   native closure. These are development controls.
2. Resolve live roots and transitive authority edges from the canonical
   journal projection, verified manifests, snapshots and currently committed
   records. Compare the incumbent's physical owner scan and per-root closure
   path with an operation-local memoized reverse walk for the whole bad
   digest set. Independently compare both with brute-force reachability on
   bounded graphs. Price discovery I/O and memory separately from whole-store
   verification and network transfer. Reject ambiguous, inconsistent,
   partially unreadable or resource-exhausted authority according to the
   evidence available for each root. Avoid a new persisted authority.
3. Compare retrieving a missing physical component by digest, keeping the
   old representation through compatible signed transfer, and proving an
   exact replacement from an existing signed named object or retained
   version. Account for virtual CDC rescans and read amplification. Restrict
   new name-based requests to a configured peer scope and identities derived
   from verified live roots. Use no cross-bucket search or automatic peer
   discovery. Require expected SHA-256, length, exact local chunk plan and
   safe generation publication. Explore whether reusable size-bounded
   streaming can avoid reconstruction per virtual chunk.
4. The existing generic CLI is available under a shared store lock. A new
   representation-changing path begins as an explicit offline operation
   under the exclusive lock, with ordinary digest repair as incumbent.
   Reconcile generation, snapshots, stale locators and background work
   before considering broader admission. Validate after reopen. Test multiple
   exact bases, stale authority selections, snapshot-only liveness, name or
   version change, wrong data, omitted or interrupted transfer, repeated
   corruption, interruption and signed scope denial. Recovery of an exact
   logical body and preservation of storage form have separate success
   counters.

Capture discovery wall and CPU, nodes and edges inspected, allocated and peak
bytes, read bytes and operations, live physical size, stage and carry writes,
network bytes and requests. Use distinct generated namespace scales and
transitive sharing plus authentic releases. Use simple adversarial graphs for
correctness and refusal limits. Freeze qualification arms before opening
the authentic confirmation inputs. Preserve failures across retirement,
tier movement, repack, prune, snapshot expiry and restart.

## Confirmation inputs

The archives were downloaded and hashed without decoding or timing. Sources
are exact upstream codeload tag archives. Re-fetch independently before
final confirmation. Record lawful refusal if a candidate cannot encode a
particular pair.

| Upstream tag | SHA-256 |
| --- | --- |
| libexpat/libexpat R_2_6_2 | fbd032683370d761ba68dba2566d3280a154f5290634172d60a79b24d366d9dc |
| libexpat/libexpat R_2_6_3 | 2dbff05dad8ccf08a24d2858c2c16802c22a22db6526db32ecb0fa17eea2ae61 |
| libarchive/libarchive v3.7.4 | cf7fc85b9f663c06dc2b7036b7ee54d02712167e04b07bdcc4c27553abf2d6ff |
| libarchive/libarchive v3.7.5 | 79b012035506c709495e982c36248253337c88e2e162636ec0505edff40f00d1 |

Close only with verified generic discovery on the claimed corpus and
resource regime, or a measured limitation with an explicit safe scope.
