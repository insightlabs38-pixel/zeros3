# DF160: volumes as disks for NBD clients

Contributor to DF163. Pin research/next a09ef74d (engine 6e979bc3). Own engine: blob 457da27da020df008b8ee1ecb9df456a4daa9fdc.

**Outcome.** qemu's tools, libnbd's and fio use a ZeroS3 volume as a disk, unchanged and without root: `zeros3 serve -nbd SOCKET [-nbd-write]`, or
`zeros3 nbd -endpoint URL -listen SOCKET [-write] VOLUME...` on any machine, over the signed volume API. Section 16z3 of `zeros3.go`; for users
`docs/OPERATIONS.md`, "Volumes as disks (NBD)". No persistent format, store feature or dependency was added.

## Contract
- **Exports.** `UUID` is the volume (writable where allowed), `UUID@head` the newest generation at the time of attaching, `UUID@N` generation N.
- **One writer.** All connections to `UUID` share DF149's session and its limits. The last disconnect publishes one generation if anything was edited; end of file on
  the socket comes after that. `volume publish -endpoint` now also works on a volume in use (`POST publish?volume=`): a crash-consistent snapshot of a running disk.
- **Offered, as the engine backs it:** any alignment (4 KiB or the volume's block preferred), 32 MiB per request, FLUSH, FUA, TRIM, WRITE_ZEROES with NO_HOLE and FAST_ZERO, structured
  replies with holes, DF, `base:allocation`, multi-conn for `UUID` and `UUID@N` but not for the moving `@head`. **Refused:** TLS, TCP, CACHE, resize, extended headers, any unknown flag.
- **Errors.** After a failed sync every request of every client fails until all have left. The remote adapter never sends an edit twice; one without an answer ends the disk the same way.
- **Access.** NBD has no authentication, so the only way in is a unix socket of mode 0600. TLS would need client certificates; `zeros3 nbd` or `ssh -L` serve that case today.

## Proof
- `code/oracle.py`, with libnbd as the client and a byte model: seven seeds, 84 000 requests in flight over 1 to 4 connections, 115 SIGKILLs, 126 clean stops, 435 snapshots of the disk in use, with gc and
  repack every second. Every byte, generation and native export exact; after a kill each sector holds its last flushed value or a later one (`raw/oracle.txt`).
- `code/workflow.sh`: an ext4 image through `nbdcopy`, `qemu-img convert` and `compare`, `qemu-io`, snapshot in use to qcow2, SIGKILL after a flush, `e2fsck`, native export (`raw/workflow.txt`).
- 10 tests and a fuzz target with a client written from the specification, both storage modes, race; 14 planted defects, all caught, one only after a seed was added (`raw/tests.txt`, `raw/defects.txt`).

## Cost
fio's NBD engine, 512 MiB, warm, 4 vCPU shared with the client, medians of 3 interleaved rounds (`raw/bench.md`, with p99). qemu-nbd writes a plain file in the page cache; ZeroS3 hashes, compresses and keeps generations.

| | serve -nbd (A/A) | zeros3 nbd | qemu-nbd raw | qcow2 |
|---|---|---|---|---|
| 4 KiB random read, 1 in flight | 15.8 (15.4) k/s | 2.9 | 12.8 | 12.3 |
| 16 in flight | 79 (85) | 15.7 | 41.9 | 41.0 |
| 4 KiB random write, 1 | 14.7 (14.4) | 2.5 | 12.4 | 9.1 |
| 16 in flight | 40 (43) | 13.8 | 41.9 | 35.4 |
| 4 KiB write, each flushed | 2.5 (2.7) | 0.85 | 2.0 | 1.5 |
| 1 MiB read / write, MB/s | 1307 / 242 | 739 / 235 | 1782 / 1816 | 1722 / 1875 |

- The engine alone needs 6 us for a 4 KiB read and 8 for a write; the rest of 54 us is the socket and waking both sides. Serving a lone small read on the connection's own goroutine gave 27% more
  reads at depth 1 and 28% less CPU, nothing at greater depth (`raw/inline-ab.jsonl`). Edits do not do this: they may wait for a checkpoint.
- Copying 256 MiB in peaks at 219 to 233 MB of memory, 150 to 158 through HTTP; reading adds nothing measurable to the 147 MB before (`raw/memory.txt`). qemu-nbd: 12 MB.

## Limits
- **Sequential writes are 7 times slower than a file**, with a p99 of 0.3 s where a writer outruns the checkpoint. That is the engine, not the adapter (HTTP: the same rate).
- Acknowledged but unflushed writes are gone after a crash of the server, as with any volatile cache. A client that reconnects by itself (`reconnect-delay`) would not notice; documented.
- "Allocated" is about the map only: a store that never overwrites can answer ENOSPC to any write, also after NO_HOLE.
- Not tested: a kernel `/dev/nbd`, a booted guest, power loss, a second host. No Atlas document is in the repository, so C/G2/R4/R6 were not consulted.

## For DF161, DF162 and DF163
- **Interfaces.** `newNBDServer(backend, write, volumes).start(path)` returns `stop(ctx)`; `nbdBackend` is `volumes`, `info`, `open`. Anything that implements `VolumeDevice` can be exported.
  `volErrorCodes` is now a table that also maps API errors back (`errors.Is(err, errVolumeBusy)` works on `volClient` errors). `volHandleTable.writerOf(volume)` finds the writer's handle.
- **DF162:** a group of volumes in use can be published one by one through `writerOf` and `VolumeSession.Publish`; nothing here makes that atomic.
- **DF163:** `serve` stops NBD and HTTP together within its grace period, then closes the store. Taken: section 16z3, command `nbd`, flags `-nbd`, `-nbd-write`, `publish?volume=`.
- Regenerate `rgProducerSource` (`TestDF45ProducerIdentity` fails until then; every producer sum is that of the pin). The source map is current. 11 new entries have no recorded cost; times are in `raw/tests.txt`.
