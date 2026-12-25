# DF191: archives, bundles and owners restored while the store serves

Baseline research/next bf6bbafe (DF184-DF187, engine 3ffafc0f). Integrator of DF188-DF191 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF142, 156, 158, 163, 179-187 and the current source were used; perf-book was not consulted.

## What was missing (cost map on the pin)
- Every exact way back needed the server stopped: `archive import`, `bundle import`, `owner restore`. **One lost bucket took everybody's reads and writes away for the whole
  import**: 0.1 to 0.35 s for the real packages below, 12.3 s for 100 000 keys with 3 versions.
- The way around it, a second store and `replicate`, loses versions, IDs and times. `transfer` needs a server that still has the root.
- Compared and not taken: opening a moved store once instead of twice (DF183; a shorter pause of a rare planned move); reading one bucket straight out of a domain's generation (DF156; `protect restore`
  gives the whole store in seconds); shipping the journal between generations (bounds loss, but the content must go along: a second replication).

## What was built (zeros3.go, section 16zq before the merge; OPERATIONS "Into a running server", PROTOCOL "Histories")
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
**Costs.** Content arrives uncoded: right after the restore Sphinx takes 31 MB instead of 11, after `repack` 7.3 instead of 10.5 (raw/settle.txt). 100 000 keys need 0.7 GB at the server and 1 GB at the
client (offline: 1.1 GB), nearly all metadata, and twice the time.

## Limits
- One host, loopback, SIGKILL and cuts at hooks; no power loss. The keys of a scope appear in groups, not at one moment; after a crash whole keys are there, and the rerun adds the rest.
- Maintenance waits as long as a restore runs. Volumes in use and scopes that hold anything else are refused, as offline. `-archived` of `owner delete` still needs the server stopped.
- Restores below an owner's path are refused. A keep-last rule prunes restored versions at the next pass.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt, 22: 21 caught at the end, four of them after a test was added; the last changes speed only.
