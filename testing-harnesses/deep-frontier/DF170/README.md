# DF170: marks and scans that read shared structure once

Contributor slot 3 to DF171, which integrates and runs the gates. Pin research/next d1a28c22 (engine ca04c184). Own engine: blob 01c710f3. Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5.
**Outcome: a scheduled mark no longer expands the chunk list of every manifest it touches, and no longer reads every snapshot again. No format, feature, flag or command is new.**

## What still grew with the store (pin)
The live graph already follows roots, records and volumes by their changes (DF49, 82, 117, 140). Three costs of every delta mark did not:
- **Paged lists** (DF145): a manifest that came or went had its whole list read, whatever its neighbours shared. An edit of a 60,000-row object cost 100 ms CPU; a full scan paid each version's length.
- **Snapshots**: every file was read and hashed on every mark: 157 MB and two thirds of the mark's CPU for 20 snapshots of 30,000 objects.
- **Audit**: a fixed eighth of all manifests was read again, about half of a mark at 60,000 small objects.

## What was built (`zeros3.go`, "shared chunk lists in marks and scans")
1. **List nodes are counted, not lists.** The graph keeps two counts per node: references, and references through which its rows are live too (a manifest served by an authoritative record keeps its nodes, not
   its chunks). A node is read when a count's effect changes; each carries tier shares. `listAdvance` counts, `listVisit` only reaches, for scans and for roots written during the mark.
2. **Full scans without payload checks** (`gc`, `verify`, rebuilds, explicit passes) visit each distinct node once.
3. **Audits take turns** (`graphTurn`): about 2048 records and nodes, 128 pages and 16384 snapshot entries per mark, a full turn in 8 marks in small stores and never more than 64.
4. **A counted snapshot file is read in its turn**, or at once when its inode, size, mtime or ctime changed. An explicit pass no longer reads them twice.

## Validity and fallback (for DF171)
- A count is **liveness, never evidence of intact bytes**, and stands because the node is named by its digest. Chunk presence checks, journal validation and `verify -deep` are unchanged.
- **Weaker than before:** silent damage to a manifest, list node, namespace page or snapshot is found by scheduled marks within a turn (at most 64 marks, not 8; snapshots were read on every mark). Until then its
  counts keep all it names live. Explicit passes, `gc` and `verify` read everything.
- **Fallback:** a node that cannot be read, a count out of range, or two different references to one digest abandon the graph for the full scan. A scan that meets a bad node starts again from the same enumerated
  roots and expands every list by itself, so issues and their subjects are what they were. An explicit pass recounts all nodes and drops a graph that differs.
- **A mark's namespace views can be read once.** The first version of that retry read them twice, saw no roots and called the empty live set clean; a test found it. Keep `reachabilitySettle` behind the enumeration.
- `obs`, `cur`, `keepManifests`, the DF48 memo and `deep` still expand every list, since they hand lists out.

## Measured (raw/tables.md; CPU, pin = 1, A/A in parentheses)
| input | changes | retirements | read per phase, MB | rebuild, verify |
|---|---|---|---|---|
| held out: log of 512 MB, 56 snapshots | **0.35** (1.01) | **0.38** (0.93) | 2.0 → 0.4 | 0.54, 0.51 |
| held out: 9 CPython releases as a tree, 8 rounds | 0.80 (1.03) | 0.69 (1.04) | 33.9 → 12.2 | 1.00, 1.06 (0.98, 1.01) |
| held out: the same as versions of one tar, 6 rounds | 0.93 (0.89) | 1.01 (0.94) | 0.2 → 0.2 | noise at 10 ms |
| 60,000-row list, 8 versions (synthetic) | **0.04** (0.83) | **0.05** (1.16) | 15.8 → 1.3 | 0.45, 0.51 |
| 20,000 objects, 15 snapshots | **0.12** (0.97) | **0.15** (0.99) | 634 → 34 | 0.97, 1.15 (1.17, 0.97) |
| objects that share nothing | 1.00 (1.10) | 0.89 (1.25) | 0.4 → 0.5 | 0.71, 0.84 |

- **One frozen rule was missed:** changes on the tree were to be at most 0.7. The manifests a release changes are still read, as they must be. Versions of one tar gain nothing: their edits touch most nodes.
- Resident heap is within 3%. The change writes nothing to disk. Every run ended with the graph equal to an expanded scan, a clean `verify` and a `gc`. The 20,000-object verify
  has no paged list to gain or lose by; it read 1.15 here and 0.69 in the first run, so take it as noise.

## Limits
- Still proportional to the store on each mark: journal validation (12% at 60,000 PUTs), a walk over the counted manifests in memory, the snapshot listing, and the audits once a sixty-fourth of the store exceeds their quota.
- A restart rebuilds the graph with a full scan, 1.7 s CPU for the 15 snapshots, as before. One virtual machine; real lists had thousands of rows, the 60,000-row one is synthetic.

## Tests and hand-off (raw/tests.txt)
- Six new tests and 68 named neighbours pass in both storage modes (7 and 132 s), seven under the race detector (87 s); ten planted defects are all caught. **No gate was run.**
- `df49Oracle` and `df82Oracle` now count nodes as the graph does, with an independent walk (`df170Closure`); no assertion was relaxed.
- For DF171: regenerate the source map, `rgProducerSource` and test costs (SharedNodes 5.4 s, the others under 1 s). New report fields `graph_list_reads`, `graph_snapshots_kept`.
- A new user of `reachManifest` must pass `expand` or settle `tree` itself: an unexpanded verdict holds only the record's own rows (`eachOwn`).
