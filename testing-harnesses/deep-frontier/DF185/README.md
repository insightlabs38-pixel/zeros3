# DF185: what each owner takes, in bytes that add up

Contributor slot 2 to DF187, which integrates and runs the gates. Pin research/next a0aeb32a (DF180-DF183, engine dcbaf793). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; one disk, loopback. "Atlas" P4/P7/D3 and F51 are in no branch; DF38, 49, 72, 82, 93, 132, 140, 141, 145, 159, 170, 182 and the source were used, and as
concepts ZFS (`used`, `referenced`, `usedbysnapshots`), btrfs qgroups (referenced and exclusive) and the Shapley value for games of shared cost.

## What was missing (cost map on the pin)
- `stats -bucket` compares *current objects* with each other, before compression. Versions, snapshots, volumes, trees and uploads are in no scope. **It called 0 bytes of a bucket exclusive
  that released 1.2 to 14.8 MB when it was deleted (six stores), and 188 MB of another that released 2 MB** (raw/held1.txt to held3.txt).
- `pack_file_bytes` and the like are totals of files. No report added up to the directory, and nobody was told that up to 57% of a settled store are packs' references.

## What was built (zeros3.go, section 16zo; OPERATIONS "What each owner takes"; ARCHITECTURE "Roots and reachability")
`zeros3 usage [-owners FILE] [-shared equal|separate] [-owner NAME [-charges]] [-json]` and `Store.Usage`.
1. **Three answers beside each other**: *referenced* (all it reaches; does not add up), *exclusive* (nobody else reaches it), *charged* (each record divided equally among those who reach it,
   the Shapley value; adds up exactly). Each by reason: current, only for retention, open uploads.
2. **Measures that are not mixed**: length before compression; bytes allocated here; recorded length of offloaded packs (not a bill); parity, by record.
3. **Every allocated byte once**: owned, or a line (journal, indexes, framing, dead records, caches ...). The sum is what a walk of the directory finds.
4. **The scan of `gc` carries sets of owners instead of marks.** What it visits once it visits once; sets are interned, 4 bytes per record. No second definition of what is live.
5. **No ledger.** Nothing is stored, no commit pays, a restart has nothing to reconcile; damage makes the report INCOMPLETE. No format, feature or changed flag.
6. `-owner NAME` prints only what does not depend on others' content. `-charges` adds what does, and the help says what can be learned from it.

## Results on real releases (held out, code/HOLDOUT.md; three sets, the first two led to changes; lab truth: delete the owner in a copy, settle, compare)
Final rule, set 3 (predicted: exclusive, and with its share of references; MB):

| store, records | owner | predicted | goes at once | after `repack` | pin's "exclusive" |
|---|---|---|---|---|---|
| mkdocs-material, 30.9 | bucket, 4 releases, snapshots | 12.30-12.32 | 12.31 | **14.76** | **0** |
| | bucket, 3 releases | 6.00-6.01 | 6.00 | 6.07 | 1.72 |
| | tree, 4 generations | 4.22-5.81 | 5.82 | 4.52 | - |
| | volume and fork | 1.94-2.04 | 2.05 | **4.71** | - |
| SciPy wheels, 72.7 | bucket, 4 releases, snapshots | 1.39-1.43 | 1.43 | 1.84 | **0** |
| | bucket, 3 releases | 0.69-0.71 | 0.70 | 1.13 | **71.5** |
| | tree, 4 generations | 0.71-0.78 | 0.75 | 2.49 | - |
| | volume and fork | 20.96-27.44 | 28.00 | 28.37 | - |

- **Expectation 1 (truth within the range or 3% of the store) failed for 2 of 10 owners**, off by 8%. The records themselves went as predicted in all 20 cases of sets 2 and 3 (at most 0.8% of the store off,
  "goes at once", added afterwards). The rest is `repack`, which codes *what stays* anew; for the volume above it was followed by hand. No report can foresee that; OPERATIONS says so.
- Charges equal the records to the byte in every store; referenced adds up to 1.3 to 2.2 times as much.
- **Cost**: as `stats` within the A/A spread on the real stores and on 300 000 objects with 24 snapshots (5.1 s, 1.0 GB; both spend it in the scan). 5000 buckets that share: 1.3 times; 2000 forks
  of a volume: 1.9 times, 0.23 s. 300 objects: 20 ms. `stats` itself did not change (raw/cost.txt).

## Rejected, by measurement
- **Adding owners one by one to a record's set**: 865 MB for the 5000 buckets, which became 173 when a record's set is built once.
- **References as "framing"**, and **by length to all records**: a third of a store had no owner; then raw records paid for what they do not use (raw/held1.txt, held2.txt).
- **Counts per record and owner kept up to date**: not built. Each commit, prune and collection would pay, to save a scan of 0.07 to 5 s (reasoned, not measured).

## Limits
- The division by length of a pack's reference is an estimate, hence a measure of its own. "Equal" is a convention: a big and a small user of a record pay the same.
- A scan each time: seconds for hundreds of thousands of objects, and like any reader it holds back a maintenance pass meanwhile. At most 4 million different sets of owners; beyond that it refuses.
- Beside a server the command reads another process's store: packs that change are retried, then reported as `changed_meanwhile_bytes`. Uncommitted volume blocks are seen only by `Store.Usage` in the server.
- SIGKILL and power loss were not tested, since nothing is written.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt, 18; four were missed at first and led to fixtures or checks.

## For DF187
- `UsageOptions.Owner(UsageRoot) string` is the only place that knows owners. With DF184: ask its `ownerOf(kind, id)` for bucket, snapshot, volume and tree and return the name, "" for none. A snapshot may have another
  owner than its bucket (tested). Not wired here, since that branch was not released when this was built.
- DF186 measures what each scope reaches; `reachOpts.owners` gives that for all scopes in one scan, if wanted.
- `snapScanLeaves` has one more parameter (`group`, nil as before); callers elsewhere must pass it. Textual conflict with DF184: both add a section before 17 and a line in srcmap.py; keep both. No identifier clashes with DF184 or DF186.
