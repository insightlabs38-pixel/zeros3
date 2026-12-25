# DF183: a store moves to another directory under its own server

Baseline research/next 7eb1be48 (DF176-DF179, engine 63c6aa21). Integrator of DF180-DF183 (integration and gates: last sections). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" is in no branch; DF142, 143, 167, 175-179 and the current source were used.

## What was missing (measured on the pin with code/move.py)
- The planned handoff of DF142 needs the server stopped twice. **A clean stop waits for downloads in progress while new clients are refused: one slow
  download of 150 MB took all reads away for 6.4 to 7.5 s.** The limit is the 30 s grace, after which the download is cut. DF142 had measured 35 ms, without a download.
- The whole destination was read back while writes were refused: 1.1 to 1.2 s for 1.6 to 1.8 GB.
- A server started with `-maintenance` refused to start on a sealed store, so a service restarted in the middle of a handoff served nothing.

## What was built (zeros3.go, section 13g4; a front in `serve`)
`zeros3 handoff move -store S -dest D -endpoint URL`: the serving process copies, commits and goes on from D.
1. **Pinned view and publisher are separate.** `Store.Close` was split: the old store ends its writing but stays open for reads. A download that began there ends there.
2. **Copy and proof run beside the clients**, in rounds over the whole tree. Under the pause only what changed is touched; a journal that grew is compared by digest and only its tail is written.
3. **Writes wait at the front** and run on whichever store owns the data afterwards. They fail only after 30 s (`503 SlowDown`).
4. **Records, commit point and recovery are DF142's**; no format, feature or store state is new. A failure before the commit reopens the source for writing in the same process.
5. The caller proves local authority by a random number in the staging directory. S3 credentials alone move nothing.
6. `serve` on a sealed store now leaves maintenance off instead of refusing. A handoff interrupts a maintenance pass instead of waiting for it.

## Results (raw/move.txt; median of 3, readers and writers without a pause; `real` held out: Go's own tree, engine frozen before)

| store | longest time without a read, live / stopped | without a write | failed requests | read back under the pause |
|---|---|---|---|---|
| with a slow download: real, 437 MB | **16 ms** / 7.4 s | 75 ms / 7.7 s | **0** / 47 327 | 0.06 / 437 MB |
| 60 000 objects, 312 MB | 20 ms / 7.4 s | 105 ms / 7.7 s | 0 / 48 049 | 0.09 / 313 MB |
| 300 000 objects, 382 MB | 24 ms / 7.5 s | 181 ms / 7.9 s | 0 / 48 552 | 8.5 / 382 MB |
| 400 of 4 MB, 1.76 GB | 49 ms / 6.4 s | 89 ms / 7.6 s | 0 / 41 174 | 0.05 / 1759 MB |
| without a download: real | 14 / 71 ms | 59 / 294 ms | 0 / 890 | 0.03 / 288 MB |
| 300 000 objects | 20 / 181 ms | 169 / 557 ms | 0 / 1866 | 0.2 / 232 MB |
| 400 of 4 MB | 53 / 83 ms | 73 / 1226 ms | 0 / 1286 | 0.07 / 1609 MB |

- With nothing moving (A/A) the longest time without a read is 9 to 11 ms, 39 ms for the 4 MB objects. Failed requests are the sum of three runs of clients that retry every 2 ms.
- No acknowledged write was lost, every download was complete, every destination passed `verify -deep`. 36 SIGKILLs at random times: the same (raw/tests.txt).
- **Costs.** While copying, the p99 of reads rises from 3 to 5-10 ms (64 to 84 for 4 MB). Peak memory is 40 to 110 MB above the A/A run: two open stores, and buffers.
  The write pause grows with the number of keys, since the copy is opened twice: once as a check, once as the writer.
- 2 of 9 kills failed at first, by the third defect above.

## Limits
- One machine, one process, local file systems; SIGKILL, no power loss. **Planned moves only: no failover, no second host**, and none is claimed.
- Under the pause a file proven by the same command is trusted by inode, size and times. Media damage in those seconds is not seen; `move` without `-endpoint` still reads everything.
- A write that outlasts `-wait` makes the move give up. Volume sessions end as at a restart. `-nbd` and mounts must be stopped. Stores with a remote are refused, as before.
- The service's `-store` must be changed by hand; a restart on the old directory serves old data, read-only.
- Tests: raw/tests.txt. Planted defects, all 10 caught at the end, one of them after a test was added: raw/defects.txt.

## Integration of DF180, DF181 and DF182
All three were READY on the common pin with released leases; merged heads f90d918d, c1934a4f, 43d7e736. Each keeps its own report. Every line that a branch added was looked for in the result; what is missing was reconciled as follows.
- **Allocations.** All had taken section 16zk. Now DF180 16zk (`pool`, `/_zeros3/v1/pool`), DF181 16zl (`replica`, `root/check`, `root/mend`), DF182 16zm (feature `snapcatalogs`, `ZSCR`, `ZSN1`), DF183 13g4.
- **How a snapshot travels.** DF181 sends differences, DF182 catalogs. Now: by catalog if both servers know them; 256 or more missing manifests come as DF181's edits; without a catalog as a difference, else whole.
- **Checks did not know the catalogs' map nodes.** `root/check` and the pool's verification now read them from storage; a damaged node is reported and can be mended, though the rows below it cannot be read.
- A pool compares descriptors and accepts a catalog's own commitment in transit, since the verification after it asks for the descriptor's.
- **An import leaves an existing store at its level** (documented since DF130), so there it keeps the descriptor. `TestDF182Portable` now imports into a store in use; `TestDF181SnapshotTransfer` runs with catalogs off, `TestDF183CatalogTransfer` with them.
- DF181's fix of `stream verify` is in: the flake of `TestDF179GroupLifecycle` is gone.

`TestDF183GroupLifecycle`: a served store with a capture series, a replica and a pool moves under writers. Address, store ID, proofs and placement stay valid and nothing is sent again; the next capture goes on from there. A node
damaged at the replica is mended. Then the moved store is deleted, and captures and pool give everything back from the other server alone.

## Gates (raw/gate.txt)
Commit a15a41fb, engine dcbaf793; the commit after it holds only this report.
- **`scripts/validate.sh fast`: exit 0, 224 s**; 2931 selected, 2639 pass, 292 skip, 0 failing. **It was the fourth start.** The first stopped at the format of a lab file; the second and third each failed one test and found a real defect
  (the import above; a move that told its result before it was over). Each was corrected and the whole gate run again.
- **`scripts/validate.sh authority`: exit 0, 1137 s, started once**; 3308 selected, 3026 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips.
- 305 of 3433 tests have no recorded cost (8.9%); the limit is 10%. Not run: race lanes beyond the named tests, root-qualify, qualify.
- The table above is of engine f9283435, before the merge. One run of `real` on the merged engine (d4cbfc6e): 14 ms without a read, 78 ms without a write, 0 failed.
