# DF208: branches of a file tree, brought together again

Contributor slot 1 to DF211, which integrates and runs the gates. Pin research/next 55807f47 (DF204-DF207, engine 367e0d4c). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. Used: DF150, 161, 179, 197, 204, 206, 207 and the source; the Btrfs pages on send/receive and reflinks and CephFS on snapshots, by summaries of the pages. perf-book was not consulted.

## What was missing (cost map on the pin)
- Branches were there and cheap: `tree fork` writes one small root. **But only one side could win**: a transaction puts a fork over the head, and what the tree got meanwhile is lost or the request refused.
- Nothing said what two branches have in common, and nothing could: **a fork numbered new files as its origin did**, so one inode number was two files.
- A working copy without a mount lost renames: `sync` compares names, so a moved directory is removed and made anew.

## What was built (zeros3.go 16za2; ARCHITECTURE "Branches", OPERATIONS "Working on a branch of a tree", PROTOCOL "Merging branches of a tree")
1. **`tree merge TREE BRANCH`** (`POST /_zeros3/v1/tree/merge`, `Store.FileTreeMerge`): a fast-forward, or a three-way merge by files, not paths. Renames, links, removals, content, attributes and extended attributes are separate facts. Seven kinds of conflict, listed with
   paths and changed ranges; with one, nothing changes. `-resolve PATH=ours|theirs`, `-prefer`, `-plan`. Contents are never merged.
2. **File identity across branches**: a fork numbers on at a random distance of 2^40 or more. Merges keep every number, and no table of numbers is needed.
3. **The common generation from the heads alone**: a root says what it has taken from other trees (version 4, feature `treemerge`, only once a tree took another's generation over its own). Pruned history does no harm while the common generation is there. What is not certain is refused.
4. **In transactions**: `"merge": {}` beside `from`, so several trees and an object are brought forward in one decision.
5. **`tree diff [-common]`**, and **`-track FILE`** for `export`, `import`, `sync`: renames on the host are followed by inode and birth time, as a hint; the sync still makes both sides equal.

## Held out (code/HOLDOUT.md, fixed before the fetch; raw/held.jsonl; medians of 3 rounds)
| base, ours, theirs | kubernetes 1.29.0, 1.30.0, 1.29.8 (6356 files) | matplotlib 3.8.0, 3.9.0, 3.8.4 (4465 files) |
|---|---|---|
| conflicts, all as the oracle has them | 113 | 107 |
| branch: fork / `cp -a` / git worktree | **8** / 194 / 596 ms | **12** / 133 / 564 ms |
| merge, command included: here / exports, merge of directories, sync on the pin / git | **0.32** / 2.01 / 1.42 s | **0.21** / 1.11 / 0.41 s |
| written by it | **2.6** / 416 / 13 MB | **0.02** / 329 / 1.7 MB |
| store after gc and repack: here / pin | 135.3 / 132.8 MB | 83.9 / 83.9 MB |
| directory renamed in the working copy, theirs merged: conflicts with / without `-track` | **0** / 8 | **0** / 5 |

- Every result equals the oracle after the branch was deleted, collected and the store repacked. Git merges lines, so its result is another one and only cost is compared; its store was not packed.
- **The oracle was corrected after the fetch**: it had no rule for a directory that ours removed and theirs put a file into (matplotlib). The documentation had it before, and the engine followed that.
- **One expectation was wrong**: without `-track` matplotlib has 5 conflicts, not one for each of 4 changed files. Theirs also adds a file below the renamed directory.
- **More space than the pin's way for kubernetes, 2.5 MB**: all files of that archive have new times, so both sides changed every inode, and the merge rewrote the map.
- **These sets say little about taking over**: of the 196 and 177 paths that theirs changed, 113 and 107 conflict, and most of the others are equal in ours. 46 files came over for kubernetes, none for matplotlib. The model covers the rest.

Scale (synthetic, raw/scale.txt): 10 changed files a side merge in 1.8 ms in a tree of 20 000 files and 1.4 in one of 200 000. 1000 scattered ones take 1.5 s in the latter, since they touch most leaves of the map. Listing conflicts reads all names: 0.4 s there.

## Proof
- **An oracle of its own** (zeros3_df208_test.go): it reads three whole states through the public reader and applies the documented rules to each file and name. About 40 000 merges of random histories, branches merged in both directions again and again, agree in result and conflicts. It found three mistakes, all mine; an older test of DF150 found a fourth.
- Copies of the store at every step of a merge, branches written and merged by four clients beside collection, forks of older builds, branches from another store, lists that are full. Race detector and 3.5 million fuzzed roots: nothing.
- 40 of 40 planted defects are caught (raw/defects.txt), three only after tests were made stronger. Built commands offline, on a server, and through a FUSE mount: raw/cli.txt. Runs: raw/tests.txt.

## Limits
- Whole files only; no merge of text or records. Files with several names that were made again count as other files.
- **`retain` can take the common generation away**, and then a merge is refused. Nothing pins it; the documentation says what to keep.
- When each side took the other's state while both went on, there are two common generations; the caller has to choose one.
- A branch of a build before DF208 merges once. If such a build put several forks over one tree, only the last is known: a merge of an earlier one could bring back what was removed. Not detected.
- Numbers are random: two forks of one generation that make a million files each meet with a chance of about 2 in a million, and that is not detected either.
- One host, SIGKILL not tried here (copies at hooks), no power loss.

## For DF211
- **Taken:** section 16za2, file tree root version 4, store feature **`treemerge`**, `tree_api` 2 in discovery, routes `tree/diff` and `tree/merge`, codes `NoCommonGeneration` and `MergeConflict`, `tree` flags `-plan -prefer -resolve -base -common -limit -track`, field `merge` of a transaction's root.
- **To plug in:** `Store.FileTreeMerge(tree, TreeMergeRequest)` for one tree; `TransactionRoot{From, Merge: &TransactionMerge{...}}` to decide it with other members; `Plan` lists conflicts without a writer. `errTreeConflict` and `errTreeNoBase` tell the two refusals apart.
- **New code that makes a tree out of another one's root must use `Store.ftSucceed`**, not a copy of the root: it gives the new range of numbers and keeps what is known. `adopt()` still does, without looking at which trees are gone.
- A portable branch works if its ID is kept: base and branch are named by commitment (TestDF208OtherStore). The base must be in the target store.
- Shared code that changed: `ftDiffKeys` and `ftCompare` (DF207) look keys up leaf by leaf; imports under a new ID and `stageFork` go through `ftSucceed`; `-base` of `tree` is a generation for `bundle-export` only, and `TREE@GEN` for `merge`.
- The source map is regenerated (one new row). **Not regenerated:** producer sums (three TestDF45 tests fail until then), test costs (seconds in raw/tests.txt). **No gate was run**, by assignment.
