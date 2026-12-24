# DF179: captures, one instant of an application's roots, moved and restored as a unit

Baseline research/next 6aa24f04 (DF172-DF175, engine f08b0fa8). Integrator of DF176-DF179 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, PostgreSQL 16. "Atlas" is in no branch; DF119, 121, 140-175 and the current source were used, and as specifications PostgreSQL's
`backup_manifest` and low-level backup rules, the crash-consistent groups of Kubernetes' VolumeGroupSnapshot, and VSS's division of writers and requesters.

## What was missing (cost map on the pin)
- Snapshots, volume generations and tree generations were taken one by one. **Parts of one application taken that way never fit together**: 40 of 40 attempts below. DF160 had left this open.
- Volumes and trees moved between running servers by what is missing (DF163), snapshots did not. Exports started again after an interruption.
- Archives (DF158) already carry many roots at once, so the missing part was the instant, the record and the workflow, not another file format.

## What was built (zeros3.go, section 16zj)
1. **One instant.** Layers of the volumes in use are frozen, and buckets and heads looked at, while edits, publications and the namespace stand still. If a write was acknowledged before
   another began, no capture has the second without the first. That is a crash's state, not more: client caches are not in it, servers have no common instant, and a quiesced application is the caller's word (`-declare`).
2. **The record is a generation of a small file tree**, published last. No root format, store feature or codec is new; archives, bundles, `transfer` and retention work on it unchanged.
3. **Completeness by the application's own list**, a file of its state as `sha256sum` or `backup_manifest` writes it; checked at the capture and again on the restored files.
4. **`send`**: members by what the destination lacks, now also snapshots (`transfer -snapshot`), the record last. **`restore`** from a stopped store or archives, whole or in part. Both go on after an interruption by digests; there is no progress file.
5. **Fixed, a defect of the pin: a writable mount deleted the generation it had begun with** once it committed without a change (every 5 s) and then with one. Found because it would have deleted captured generations too.

## Held-out results (code/HOLDOUT.md, fixed before the data was fetched; raw/instant.txt, raw/economy.jsonl; one run)
PostgreSQL on a mounted tree, documents in a bucket and a volume, written without a pause; every capture restored, recovered by PostgreSQL and compared:

| 20 each | parts that do not fit | command | writers wait, p50 / max |
|---|---|---|---|
| **capture** | **0** | 12 ms | 0.12 / 0.25 ms |
| one by one, documents first / last | 20 / 20 | 29 / 29 ms | - |

Client-go as objects, prometheus on an ext4 image, pgbench scale 8 (818 MB logical, 305 MB as files), then their next releases and 4000 transactions:

| | first state | next state |
|---|---|---|
| `send`, content (on a link declared as 100 Mbit/s) | 296 MB (35) in 1.1 s | **67 MB (8.4)** in 0.4 s |
| archive lzma / gzip | 10.4 / 25.7 MB in 12.0 / 0.7 s | against its base **3.3** / 5.3 MB |
| tar.xz -1 with sha256sum | 12.1 MB in 2.0 s | 13.2 MB in 2.2 s |
| restore: second store / lzma archives / tar.xz, checked | **0.44** / 0.96 / 2.1 s | **0.59** / 1.25 / 2.5 s |

- Every restored file was equal, with the first store deleted. Extra space while restoring: none measurable. A directory of 209 documents: 0.04 s from the store, 0.10 from archives.
- After three kills a restore took 0.42 s instead of 0.58 (store), 0.63 instead of 1.27 (archives).
- **Missed: the disk's next state was to take 15% of its first; it took 30%** (7.8 of 25.9 MB), documents 0.3%, PostgreSQL 23%. Whole blocks around small changes are sent. The other bounds were met.
- The first run did not print two numbers; the lab was changed and run again with the same engine. LZMA costs CPU: 12 s for the first archive.

## Limits
- One server per capture. A capture that is to be sent on needs the last one sent at the source, and a member written at the destination takes no more.
- Members keep their own retention: `volume retain`, `gocache -keep` or a deletion can break a capture; `show` reports it, nothing prevents it.
- A running server's capture is restored through an archive or a copy. Archives with bases need the source stopped (as DF158).
- A crash between members and record leaves a snapshot or generation that no record names. A mounted tree counts with its last commit. Crash cuts are at hooks, power loss was not tested; one host, loopback.
- Tests: raw/tests.txt. Planted defects, all 17 caught at the end: raw/defects.txt.
