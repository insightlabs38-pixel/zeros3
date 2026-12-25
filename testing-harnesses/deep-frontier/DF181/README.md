# DF181: replicas, a series of captures kept complete and proven on a second server

Contributor slot 2 to DF183, which integrates and runs the gates. Pin research/next 7eb1be48 (DF176-DF179, engine 63c6aa21). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback. "Atlas" is in no branch; DF119, 120, 157, 163, 176-179 and the source were used, and as methods rsync's differences to what the
receiver has, ZFS's `send -i` between named snapshots, restic's `check --read-data` and `copy`.

## What was missing (cost map on the pin, Go's `src` as 11,006 objects, 114 MB)
- **A snapshot's metadata went whole, two or three times, for every generation**: 14.8 MB on the wire to bring 6 changed files (0.2 MB). Volumes and trees already went by map nodes.
- **Every manifest that arrived became a file and an fsync** until some other small write had raised the destination's level: 22,010 files after two generations, 210 MB instead of 124, 1.5 s of CPU.
- Nothing said how a destination lies to its source: `capture send` moves one capture and believes the destination's index. Reading back needed a stop (`capture verify -store`), always of everything.
- A destination was cut off for good once the source had pruned the generation it stands on, even if the next one names it as its parent.

## What was built (zeros3.go, section 16zk; no store format, feature or root kind)
1. **Snapshots as differences**: descriptor by steps over keys, manifests as edits of those they replace, against a snapshot that both have. The receiver takes only the descriptor whose SHA-256 the
   difference names. Used by `transfer -snapshot`, `capture send` and replicas; anything unexpected, or an older server, goes the old way.
2. **`root/check`**: a running server reads what a root needs from storage, without caches, repairs or optimized bodies standing in, whole or `since` an older generation. **`root/mend`** stores again what no copy can be read of.
3. **`zeros3 replica update | status | verify`**: missing captures in order, each read back; a record file at the client with what was proven, when, and how old the oldest read is that the proof stands on. A
   replica that is ahead or has parted is refused. Nothing is deleted except by `-keep`.
4. Descent by recorded parents where the source no longer has the base. Discovery once per command.
5. **Fixed, a defect of the pin:** `stream verify` (DF177) called a stream damaged whose last segment is full and not yet in the catalog, a state that a crash or a capture beside a writer leaves.
   `TestDF179GroupLifecycle` fails by it in 19 of 240 runs of the pin, and failed in 33 of 240 here; after the fix in 0 of 300.

## Held-out results (code/HOLDOUT.md, fixed before the data was fetched; raw/). Cilium as objects, Prometheus on an ext4 image, client-go as a tree, 4 captures; 3 rounds, medians
Captures 2 to 4 together, 34.6 MB of content in every arm:

| | metadata, both legs | requests | wall | CPU source / replica |
|---|---|---|---|---|
| only changed files written: pin, `capture send` | 18.4 MB | 174 | 0.76 s | 0.20 / 0.99 s |
| `replica update -verify none` | **0.59 MB** | 165 | 0.69 s | 0.33 / 0.50 s |
| `replica update`, read back | 0.60 MB | 183 | 0.83 s | 0.34 / 0.74 s |
| all files written again: pin | 27.5 MB | 174 | **0.84 s** | 0.30 / 0.84 s |
| `-verify none` | **4.1 MB** | 165 | 1.04 s | 0.66 / 1.09 s |
| read back | 4.1 MB | 183 | 1.29 s | 0.61 / 1.55 s |

- First capture, 104 MB: 0.53 s against 1.21, 0.64 read back. The replica holds 148.6 MB in 58 files against 174.8 in 6605.
- Every capture was restored from every arm after the source was deleted, with both engines: equal.
- **Where every object is written again, the new way is slower on loopback** (1.25 of the pin): 0.2 s for 23 MB less, which pays on links below some 0.9 Gbit/s (arithmetic, not measured). With 10 ms on every request (raw/faults.jsonl): 0.80-0.85 s against 0.87.
- Reading back `since` costs what is new (34.7 MB). Everything, server running: 107 MB in 0.10-0.11 s from the page cache; the pin's `capture verify` with the store stopped 0.52-0.54.
- 40 places altered in the packs, 2 seeds: the pin stops at the first bad file, `status` says `current` (it reads nothing), the check counts all 30 / 29 that the newest capture needs, `-mend` brings back 30 / 30 (one lay below a damaged manifest).
- A destination that has the same files as other objects: 40.2 of 104.4 MB sent, as before. The client killed 6 times and the server twice: 1.00 and 1.01 of the content in all attempts, the pin 0.98 and 1.08 (what was
  under way at a kill is not always counted). No gain: the mechanism is the same, and an upload batch that is cut is lost.
- Archives with bases (offline): next state 2.4 MB gzip in 0.28 s, 1.9 lzma in 1.8 s, against 9.6 MB of plain chunks. Over a slow link `-wire-link-mbit` or an archive is smaller.

All bounds of the plan were met. Two deviations: istio is not served by the module proxy, client-go took its place before the first run; after the runs the engine (c8f69ea3) got a bound on what the edits in one
message can expand to, a count, and the fix of `stream verify`; the measured paths did not change.

## Limits, and what DF183 can rely on
| | |
|---|---|
| source | any running server with the series: buckets or prefixes, volume generations, tree generations |
| replica | one running server that the operator names; receives only; may feed another one |
| proof | of a moment, by the replica's own server, possibly out of its page cache; not of a hostile server |
| history | what the source still has, in order; `-latest` leaves gaps for good; retained captures stay restorable |
| not there | failover, merging, live object versions, discovery of peers, proof of placement (DF180), automatic deletion |

- `status` compares commitments only. Damage after a check is found by the next full one. **A snapshot of 330,000 objects: the pin refuses** (64 MiB limit of an answer). Now 15 s, then 43 KB of metadata
  for the next one with 100 changes; up to 0.96 GiB of memory at the replica. One of 12 such first transfers broke off for a reason that was not found (raw/scale.txt); a rerun completed it.
- A full check is as long as reading everything once, and uses half of the processors.
- One host; crash cases are kills and cut requests, not power loss.
- **Taken:** section 16zk, command `replica`, `/_zeros3/v1/root/{check,mend}`, discovery `replica: 1`, parameters `since` and `from` of `root/snapshot`, `generations` of `capture`. For callers: `updateReplica`, `CheckRoot`, `mendRoot`.
- Changed elsewhere: `SnapshotImport` split; imported manifests go inline; `snapManifestBatch` is a variable; `transferRoot` takes a base the source has pruned if descent is shown, so `TestDF163TransferRefusals` now
  makes a real gap for the refusal it asserts. One line in srcmap.py; **source map and producer stamp are not regenerated.**
- Tests: raw/tests.txt; planted defects: raw/defects.txt; mixed engines: raw/compat.txt.
