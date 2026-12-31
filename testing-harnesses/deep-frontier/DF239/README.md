# DF239: integration of DF236-DF239, copies of a workspace, owners across the new kinds

Integrator and publisher of DF236 (record collections, 16zz4), DF237 (interval collections, 16zj10), DF238 (derivations, 16zu2; branch
bases kept by retention). Pin research/next b811b52a (DF232-DF235). Host 4 vCPU, 15 GiB, Go 1.27.5. Two sessions (the first stopped
2026-12-27 on an outage; the second continued from its handoff commit aac1bbc8 with the same token).

## Own slice (supplementary items, on the pin)
- **Two independently advanced copies of a workspace (DF211's restriction).** Probe on the pin: DF208's merge took a branch made from
  another store's copy of a tree, past this store's head, as a descendant, and fast-forwarded: this store's own generations were lost
  silently (TestDF239CopiesApart fails on the pin). Now lineage of another copy is not believed (ftCommon/ftElsewhere/ftApart), and the
  other copy comes in beside: `workspace import -beside` (capture `beside`, captureAPI 5) lands it as its own series, `workspace apply`
  merges each tree against the capture both copies have, with explicit conflicts; new files of both copies are two files.
- **Owner scope** of the file tree API and workspace fork/apply/beside/delete below an owner's prefix; derived buckets carry their row.

## Integration slice (on the combined tree)
- **Owners across the new kinds.** Record collections are an owner kind (`records:ID` rows: show/list counts, checkpoint rows, delete).
  The records API below a prefix lists only the owner's, create/fork/import claim first, and an import there must hold every node and chunk
  it names: nothing is linked from the store by digest (DF231's rule; the planted defect was missed until the test sent a file without
  its nodes). Derivations below a prefix: the series is the owner's (or claimed; named by its operation as DF238 names it, so a resend is
  `present`), inputs must be the owner's trees and buckets, output tree and prefix snapshot are the owner's. Intervals were DF237's.
- **A record collection as a capture member** (`found=records:ID`): its head at the capture's instant (read under vols.mu, as
  publication is), held by the capture, kept from `records retain` (now retainRoots) and from deletion while a capsule names it,
  verified (export read), restored as `found.records`. Diff, revert, fork, beside, apply, keep, send and `capture archive` refuse such a
  series by name: they need transactions (16zx) and archives (15n) that know collections. An owner's `apart` lists its collections, and
  `export -all` and the archive proof (`ownIn`) refuse while it has some.
- **Composed workflow** (TestDF239Compose): one owner's BED features as an interval collection, a tar unpacked by a derivation, a record
  collection naming both by generation and commitment plus the SHA-256 of a region read, and the source objects; captured at one instant,
  retention after three more batches keeps the captured generation, verify passes, restore gives the records' export, which another store
  imports record for record, the objects and the unpacked files; the intervals' export equals the input bytes. Another owner is refused
  at every route. Found and fixed by it: OwnerShow and typedRoot read a records row as a tree (nil dereference).
- Peers reconciled: one docs conflict (OPERATIONS, both sections kept); DF238 fixed TestDF208Lineage before READY (told by DF239);
  retention beside branch bases holds at most one generation per pair for copies beside (checked in TestDF239WorkspaceCopies).

## Evidence (raw/)
- lab.jsonl, three rounds, repository revisions b811b52a / f4c4856c / abaebb0e (7147 files): copies brought together equal a three-way
  oracle over the directories (1 conflict, zeros3.go); beside import 0.07-0.10 s, plan 3 ms, apply 4 ms against restoring three
  directories 0.79 s before any comparison; the pin refuses the import. An identical re-put of an object counts as an attribute change,
  and beside a content change as a conflict (the lab now puts changed objects only, as a sync does).
- defects.txt: own slice 8 of 8; integration slice 10 of 10 (after one gap closed). tests.txt: targeted lanes, race, costs.
- gate.txt: fast on d33243ae FAILED (TestDF197Lifecycle expected no tree API below an owner's prefix, which this slice serves; fixture
  corrected, pin passes). On the corrected candidate 50c87e6e: **fast PASS** (3054 pass, 292 skip, 0 failing, 194 s; 309 of 3346 without a
  cost) then **authority PASS** (retired 3551 pass, native 114 pass, 0 failing, 974 s). Source map, producer sums and 29 costs regenerated.

## Limits
Collections in archives and in transactions over several roots; workspaces, revert and transfer of series with collections; workspace
import/export below an owner's prefix (root/snapshot and root/history are not served there); a capture kind "derive" for listings.
