# DF243: an application's state as one independent closure, record collections in archives; integration of DF240-DF243

Integrator and publisher of DF240, DF241, DF242 (sections in their reports). Pin research/next 04a60687 (DF236-DF239). Host
4 vCPU, 15 GiB, Go 1.27.5. Last group of DF204-DF243.

## Selection
The strongest delivered features compose into one application: objects, trees, volumes and (DF236) record collections, captured at
one instant and owned (DF239). But it could not leave the store as one copy: on the pin `archive create -all` silently left every
collection out (probe: the archive held the tree only), `capture archive` refused a series with a collection, an owner with
collections could not be archived or proven archived, and so recovery plans (DF235), media sets (DF234), protection files and the
Python reader never saw them. Compared against record collections in typed-root transactions (16zx; needs the records lock inside
the transaction writer protocol, left in IDEAS) and a composed test only. Selected: collections as archive roots. Oxbow (OSDI26)
composes components by shared metadata while each keeps its contract; here one container, each kind its own catalog and feature.

## Own slice
- **Archives** (15n): a generation of a collection is a root: its root and nodes are records (kind 6), its values content (chunks
  shared with objects and files of the same bytes), its catalog lines list every record (`rec`: key, size, SHA-256, value as text,
  base64 or rows), or with a base what changed. Feature `records` fences older builds and readers. `-records ID[@GEN|@all]`; `-all`
  takes every generation. Import gives each root its bytes and commitment back, continues heads, reruns after a cut. zs3archive.py
  lists, cats, extracts (JSON lines) and verifies collections with Python alone. Written again from the archive: the same bytes.
- **Through it**: `capture archive` and restore from the archive; `owner archive`, `export -all` below a prefix (the owner's
  collections only: `records=` of another owner's is refused), `owner delete -archived` (ownIn); recovery plans count every
  generation of every collection and check it after `recovery run`; `archive import -endpoint` gives a running server each
  collection as one export file through its records import.
- **Workflow** (TestDF243Workflow): one owner's instrument data as objects, a tree and a catalog that names each file by tree
  generation and commitment and keeps each sample's report (the same bytes: chunks shared), captured per run; the owner's archive
  proves to hold it; the store's archive is protected, damaged, repaired byte for byte; a recovery plan restores a store that checks
  equal, whose captures verify, whose catalog is record for record the source's and whose tree is what the catalog names; a random
  control shares nothing and costs its bytes; a running server takes the control's archive once, then reports it present, and
  refuses a generation its own head does not lead to; a capture's revert of a series with a collection is refused by name.

## Integration (DF240, DF241, DF242)
- Merged DF240_READY 57ad3602, DF242_READY 6f1e9fc5 (clean) and DF241_READY e8f3b049 (one conflict: the source map, both rows kept,
  regenerated). All on pin 04a60687, leases released, author and committer insightlabs38-pixel, no trailers.
- Interactions checked: a server's archive of a store with collections, coded with DF240's lent workers, equals the store's byte
  for byte; DF241's rules end a collection's old generations but the captured one (named held by its capture), `archive -all` then
  holds what stayed, and a recovery plan carries the rules (GENERATION_RULES.json) and every generation: the restore checks equal
  (TestDF243Lifecycle); a DF242 table with position deletes travels in the workflow's store archive and its live rows are the same
  after recovery. Interaction lane (DF240-DF243 tests with DF158/203/234/235/236/239 neighbours) passes in both modes, and under race.
- Producer sums regenerated, source map 141 entries, costs of the group's 22 new tests added (existing entries unchanged).

## Evidence (raw/)
- lab.txt / lab.jsonl: four revisions of another repository (ravel, 48 MB) as tree + record index; copy and exact restore of every
  generation. Kept: candidate archive 3.95 MB, pin (tree archive + records export) 4.16 MB, Restic 0.18.1 (files + SQLite) 8.36 MB;
  restore 0.39-0.46 s / 0.40-0.44 s / 3.35-3.42 s. Copy 3.40-3.58 s vs pin 2.84-2.91 s vs Restic 3.30-3.34 s (ingest included):
  the candidate's extra 0.6 s is LZMA over the collection's metadata (0.47 s; 0.04 s uncoded). Control (random): all three ~22.16 MB.
  First runs coded small values as base64: catalog 1.8 MB; text values made the archive 7.5% smaller than the pin's copy.
- defects.txt: 10 of 10 planted defects caught. tests.txt: targeted lanes, both modes, race.
- gate.txt, on the frozen candidate 49efc6e8: **fast PASS** 276 s (3074 pass, 292 skip, 0 failing; 309 of 3366 without a cost).
  **authority FAIL** 1265 s: retired lane 3572 pass, 282 skip, 1 fail, TestDF236RecordsOnline; native lane 114 pass, 0 failing. Not
  introduced: DF241 measured it at 4 of 20 on the pin; a writer's last retain passes over the generation the test's reader holds.
  Fixture corrected (one more retain after the reader stops; assertions unchanged): 40 of 40 runs pass, and it passes alone in the
  authority and normal lanes. A failed gate plus a focused correction, not a clean authority run.

## Limits
Collections in transactions over several roots (so capture revert, apply, workspaces); records in the root transfer protocol
(a server gets every chunk of a collection's export); `capture send` of a series with a collection. TestDF201Serving is
intermittent on the pin (DF241: 5 of 20) and was not touched; it passed in this gate.
