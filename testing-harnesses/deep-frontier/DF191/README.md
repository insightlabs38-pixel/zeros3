# DF191: archives, bundles and owners restored while the store serves

Baseline research/next bf6bbafe (DF184-DF187, engine 3ffafc0f). Integrator of DF188-DF191 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF142, 156, 158, 163, 179-187 and the current source were used; perf-book was not consulted.

## What was missing (cost map on the pin)
- Every exact way back needed the server stopped: `archive import`, `bundle import`, `owner restore`. **One lost bucket took everybody's reads and writes away for the whole
  import**: 0.1 to 0.35 s for the real packages below, 12.3 s for 100 000 keys with 3 versions.
- The way around it, a second store and `replicate`, loses versions, IDs and times. `transfer` needs a server that still has the root.
- Compared and not taken: opening a moved store once instead of twice (DF183; a shorter pause of a rare planned move); reading one bucket straight out of a domain's generation (DF156; `protect restore`
  gives the whole store in seconds); shipping the journal between generations (bounds loss, but the content must go along: a second replication).

## What was built (zeros3.go, section 16zr; OPERATIONS "Into a running server", PROTOCOL "Histories")
1. **`archive import`, `bundle import` and `owner restore` take `-endpoint`.** The client opens the files and serves them, in its own process, as a source of the existing transfers between servers. The
   server names what it lacks; nothing is staged there but content. Manifests and chunks go in the archive's order, so a block is decoded about once (3.2 times faster, raw/defects.txt).
2. **A history is one request.** Its scope is closed to other writers (`503 SlowDown`) while the server proves that all content is there, reserves every budget and commits. All steps of a key are in
   one group, so nobody sees an older version as the current one. A conflict or a full budget changes nothing, and is found before content is sent.
3. **A hold with a time limit** keeps maintenance away from content that no root names yet.
4. No store format, feature or root kind is new. The result is the offline import's: IDs, versions, times, commitments, and byte for byte the same archive of it.

**Defect of the pin, fixed:** `owner restore` into the store the owner came from, cut between two of its buckets, was refused when run again ("is attached to this store").

## Results (held out: code/HOLDOUT.md, fixed before the data was fetched; raw/held.jsonl; medians of 3; neighbour: 3 clients)

| one owner comes back | werkzeug 6.8 MB, 215 versions | Sphinx 29.6, 890 | pandas wheels 23.8, 1 | 100 000 keys x 3 (synthetic, 1 run) |
|---|---|---|---|---|
| **neighbour's longest wait for a write: serving** | **8 ms** | **11** | **11** | **54** |
| server stopped | 152 | 328 | 119 | 12 337 |
| requests that failed: serving / stopped | 0 / 60 | 0 / 133 | 0 / 46 | 0 / 5194 |
| the restore itself, gzip archive: serving / stopped, s | 0.14 / 0.15 | 0.35 / 0.33 | 0.11 / 0.12 | 23.5 / 12.3 |
| lzma | 0.15 / 0.17 | 0.41 / 0.35 | 0.17 / 0.17 | - |
| second store and `replicate` (versions lost) | 0.23 | 0.80 | 0.21 | - |
| not collected yet: s, MB sent | 0.05, **0** | 0.16, 0 | 0.02, 0 | 17.2, 0 |

With nothing going on the longest wait is 5 to 24 ms, p99 of reads 1.1 ms; during a restore 1.4 to 3.3 (4.5 for 100 000 keys).
**Expectations.** Met: 1, 2, 4, 5. Of 3, gzip is met; **missed: lzma takes 1.17 times as long as the stopped server for Sphinx**, and as long for pandas.
**Costs.** Content arrives uncoded: right after the restore Sphinx takes 31 MB instead of 11, after `repack` 7.3 instead of 7.1 (raw/settle.txt). 100 000 keys need 0.7 GB at the server and 1 GB at the
client (offline: 1.1 GB), nearly all metadata, and twice the time.

## Limits
- One host, loopback; cuts at hooks and 96 SIGKILLs of server or client in real processes, all ending exact (raw/kill.txt); no power loss. The keys of a scope appear in groups, not at one moment; after a crash whole keys are there, and the rerun adds the rest.
- Maintenance waits as long as a restore runs. Volumes in use and scopes that hold anything else are refused, as offline. `-archived` of `owner delete` still needs the server stopped.
- Restores below an owner's path are refused. A keep-last rule prunes restored versions at the next pass.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt, 22: 21 caught at the end, four of them after a test was added; the last changes speed only.

## Integration of DF188, DF189 and DF190
All three were READY on the common pin with released leases; merged heads 6fe12d6f, 2a92a7ce, d00eb1a3. Each keeps its own report. Every line a branch added was looked for in the result; one is missing, and is reconciled (the
protocol's example of discovery, which has both new entries).
- **Allocations.** DF188 and DF191 had both taken section 16zq: now DF188 16zq (`transaction`, `rename`, `/_zeros3/v1/transaction`, journal record 14, **store feature `objecttxn`**), DF191 16zr (`/_zeros3/v1/root/history`, `history` in
  `root_transfer`). DF189 and DF190 took nothing. Only the first transaction of a store raises its level; restores do not.
- **The one real conflict made no textual one:** a transaction commits on a path of its own and would have written into a scope that is being restored, or moved objects out of it. It now asks for every key it changes and gets
  `503 SlowDown`, whole.
- **DF190 removes a cost of DF191**: content sent over a slow link in coded form settled 10% larger than content sent as it is, for good; now within 3% (raw/settle.txt). OPERATIONS says so.
- **DF189's scan** reads the roots that transactions and restores make; DF188's test of the followers of the journal and the group test run on it.

`TestDF191GroupLifecycle`: a bucket whose versions were made by transactions is lost by one and collected; it comes back into the serving store coded, while transactions beside it go on and those that touch it are refused; versions are equal.
Then it is renamed by transactions, the journal folded, the packs coded; it leaves again, the store is deleted, and an import elsewhere gives the same state.

Not supported: transactions over histories, volumes or trees; restores below an owner's path; a restored scope that appears at one moment.
On the integrated engine the held-out set gave the same bytes and, in one round, times within the spread (raw/held_integrated.jsonl).

## Gates (raw/gate.txt): fast is clean, authority is not
Commit 21718d1b, engine 6979dffe; the commit after it holds only this report. Each gate was started once, one after the other.
- `scripts/validate.sh fast`: exit 0, 269 s; 2989 selected, 2697 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 1, 1240 s**; 3383 selected, 3100 pass, 282 skip, **1 failing: `TestDF152ArchivePlan`**; natively 125 selected, 114 pass, 11 skip, 0 failing. No unexpected skips.
- **The failure is the pin's.** The test deletes a random half of its objects (it ranges over a map) and wants a second `authority optimize` to refuse nothing. For 120 sets fixed by a seed, pin and candidate refuse in the same three,
  2.5%, with the same words. By the code, not proven by an experiment: a record that no object needs any more, but that is not yet collected, is built on a content that the plan would move to a greater depth; the planner knows such limits only for records outside its
  model (`extDep`). The change is refused before anything is written, and the object keeps the form it had. A repair belongs into the optimizer's search (`rgEval.nodeOK`), which this group did not touch. It is left open, and the test as it is.
- 305 of 3508 tests have no recorded cost (8.7%); the limit is 10%. Not run: race lanes beyond the named tests, root-qualify, qualify.
