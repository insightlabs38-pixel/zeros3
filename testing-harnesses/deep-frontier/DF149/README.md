# DF149: volumes online

Contributor to DF151. Pin research/next 1fc9e1f7 (engine de6605d6). Own engine: blob 5d77c47f31c44354b9d4144778923e4d5e6e3675.

**Outcome.** A server now holds sparse volumes open: one writer per volume, any number of readers of its generations, byte-range reads
and writes, zero, discard, resize, flush, publish, fork, extents and export, over the signed native API and from `zeros3 volume -endpoint`.
Section 16z2 of `zeros3.go`; client contract in `docs/ZEROS3_PROTOCOL.md`, "Volume endpoints".

## What was built
1. **Four states kept apart.** An edit is *visible* to the session when it returns, *durable* after a flush, *committed* (visible to others) in a
   generation, and *retained* if that generation was published. Edits have sequence numbers; flush returns the last durable one.
2. **Flush log** (`<generation>.zvl`). A flush writes the changed blocks as one record and syncs one file. Before, only a commit was
   durable: at least three syncs, map nodes and a permanent generation each time.
3. **Background checkpoints.** Edits go to a 16 MiB layer; a full one is committed while edits and flushes go on. Checkpoint generations
   delete themselves unless a reader holds them.
4. **Recovery with identity.** Any writer's open replays the log. It reports whose edits it found and up to which number, so a client that lost
   its handle sends exactly the missing ones again.
5. **Lifecycle.** Handles have a time to live, can be taken over, and are bounded (256, of which 16 writers). Closing the store publishes open sessions.

## Results
Flush against a commit per flush, in process, same edits, interleaved, two runs (`raw/lab.txt`; p50 us, device bytes per dirty byte):

| dirty blocks | commit per flush | session flush | bytes: commit / flush |
|---|---|---|---|
| 1 | 1427, 1588 | **80, 56** | 9.2 / 3.8 |
| 16 scattered | 2035, 2038 | **271, 180** | 2.6 / 2.0 |
| 256 scattered | 5291, 5615 | **1510, 1603** | 1.2 / 2.3 |

1800 flushes left 3 generations instead of 1802. Reusing the log's blocks is half of the gain: overwriting costs 122 to 186 us a sync, extending a file 353 to 436.

Through HTTP by an independent client on the same 4 vCPUs (`raw/client-bench.txt`; signing and HTTP are most of a small request):

| | 1 caller | many |
|---|---|---|
| 4 KiB write / read, p50 | 305 / 316 us | 16: 19900 / 25100 per s |
| 4 KiB write, each flushed | 661 us | 16: 8800 per s |
| 1 MiB write / read | 245 / 323 MB/s | 4: 277 / 905 MB/s |

- Barrier by dirty data: 4 KiB 0.56 ms, 1 MiB 2.7 ms, 8 MiB 36 ms (committed directly, written once).
- Objects (32 KiB, 8 callers) beside a flushing volume writer: 8 to 10% fewer requests, p99 4 to 19% higher; an earlier run showed 0 to 1% fewer.
- Restart after SIGKILL with a 64 MiB log: listening in 110 ms, the volume open in 52 ms. Peak memory 278 MiB for the whole mix, about 150 for a writer alone.
- Export of 256 MiB: 1.2 s, equal to the offline digest. `gc` and `repack` took the store from 1679 to 477 MiB in 12 s.

## Proof
- `volclient oracle` (own SigV4 code, byte model, SIGKILL at random times, online maintenance): 18 kills in two seeds, every
  volume and all 134 publications exact (`raw/oracle.txt`).
- 24 kill cuts at every step of flush and checkpoint, two logs at once included; random edits against a byte model; concurrent
  sub-block writers; log damage. Both storage modes, 28 named neighbours, race, fuzz (`raw/tests.txt`). Ten planted defects are caught (`raw/defects.txt`).

## Negative and limits
- Freezing a layer at half without a flush gave about 5% more sequential throughput but doubled p99 (207 to 299 against 113 to 138 ms): not kept.
- Four sequential writers outrun the checkpoint, so p95 is 96 ms; random 256-block flushes write 2.3 times the data.
- One sequence space and one writer per volume. No NBD, kernel device, multi-writer, conditional write or vectored request.
- SIGKILL and one virtual disk only: no power loss, and no second host. A damaged *last* record cannot be told from an unfinished one.
- A flushed tail is outside protection sets, bundles and readers until a writer opens the volume or `volume publish` runs.
- No Atlas document is in the repository or the audit branches; its C/R4/R6/D4 items were not consulted. No comparison with qemu-nbd or RBD was run.

## For DF151 and DF160
- **Adapter interface:** `VolumeDevice` (`Info ReadAt WriteAt WriteZeroes Discard Flush Extents Close`), from `VolumeOpenSession` or
  `VolumeReader.Device()`. Flush covers every call that had returned, from any caller, which is what NBD's FLUSH and CAN_MULTI_CONN ask; FUA is an edit and a `Flush`.
- **Taken:** store feature `volumelog`; magics `ZS3VLOG1`, `ZVLR`; `volumes/<uuid>/*.zvl`; discovery field `volume_api`; `/_zeros3/v1/volume/`;
  headers `X-Zeros3-Volume-Sequence`, `X-Zeros3-Volume-Generation`.
- **With DF148 (extents):** the session uses only `VolumeWriter` edits and commit, `VolumeReader.ReadAt`, and `volView.next` and `rows` (in `volExtents`). Hooks in 16z:
  `volGenerations`, `volWriter`, `commit`, `volRemove`, `VolumeBundleImport`. Anything that adds a generation outside `VolumeWriter` must refuse pending log records, as the import does.
- Regenerate the source map (its entry is in `srcmap.py`) and `rgProducerSource`; until then `TestDF45ProducerIdentity` fails. No producer sum changed. Test times are in `raw/tests.txt`.
