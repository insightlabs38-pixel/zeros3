# DF26 method

**Host.** 4 vCPU Intel Xeon 2.3 GHz VM, 15 GiB, ext4 root. Go 1.27.0. Baseline `fc57cd2` (DF25 close;
`zeros3.go` sha256 `2ed41e19…`).

**Filesystems.** The disk tests run on a dedicated tmpfs: `mount -t tmpfs -o size=24m tmpfs <dir>`. tmpfs
reports `ENOSPC` on write like a disk, but it has no delayed allocation and no device, so `ENOSPC` from
`fsync` (ext4 delalloc, thin provisioning) is covered only by injection (`faultJournalSync`). "Another tenant"
is a file written in 64 KiB and then halving writes until even 512 B fails, so the filesystem reports 0 free blocks.

**State map (the transitions DF26 touches).** These were read from the current source, not from older reports.

| Transition | Linearization / ack point | Under out-of-space |
|---|---|---|
| PUT / UploadPart body | chunks and packs staged in `tmp/`, renamed; manifest segments; journal group fsync then watermark | staging removed on error; not visible; 507 |
| journal append (put, delete, abort, prune) | one `WriteAt` + `fsync` per group; caller applies only on success | rollback truncate+fsync to last acked frame; **DF26:** `ENOSPC`/`EDQUOT` on write with a durable rollback does not poison |
| watermark advance | after the group fsync | unchanged: failure drops watermark and poisons (FB-01R) |
| online maintenance | carry (stage replacement packs) → condemn → swap → wait readers → unlink | **DF26:** rewrites that would leave < floor/4 are deferred; dead files and packs always go |
| recall | `recall-*.tmp` copy, verify id, rename over stub, dir sync | **DF26:** refused before staging if it would cross the floor |
| remote page cache / plan cache | disposable, no fsync, CRC-checked, verified by readers | **DF26:** skip and shrink below 2× floor |

**Oracle.** A map of the last acknowledged body per key. For a key whose last request failed, a list of the
bodies that may be visible; `nil` stands for "deleted". At each reopen, every key must hold its acked body or one
of the allowed alternatives. A key that was never acknowledged must be absent or hold an allowed body. Then
`Verify(deep)`, and no `tmp/` entries.

**Churn (`TestDF26FullChurn`).** Each round: PUT keys `k0..k39` with random sizes from 4 KiB to 1.5 MiB until the
first failure. Half the bodies copy a 2 MiB shared block, for dedup. One in five is a single-part multipart
upload, aborted if it fails. Delete about 1/3 of live keys. Prune history to 0 kept versions and run one online
maintenance pass (GC, repack, compress, raw recompression). The tenant filler is placed at a random phase
(puts, before deletes, before maintenance, or never) and removed before the next round. Reopen every third
round. Seeds 1–16 run the candidate. Seeds 1–8 run the control: the same binary with only the maintenance
space check disabled (`&& false`, scratch build, not committed).

**Memory (`TestDF26MemoryBound`).** n concurrent signed 16 MiB PUTs (UNSIGNED-PAYLOAD, ChaCha8 bodies generated as
they are sent), then n GETs drained to `io.Discard`, through an in-process `httptest` server. A sampler reads
VmRSS and HeapInuse every 5 ms. The figure reported is peak RSS above the RSS after GC before each n. That RSS
includes the client's goroutines and transport, which are the same in both arms. Heap includes garbage that GC
pacing has not yet collected. Two alternating runs per arm, while no other job ran.
