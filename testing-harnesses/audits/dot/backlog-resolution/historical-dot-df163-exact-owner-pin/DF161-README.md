# DF161: file trees and snapshots as mounted file systems

A file tree (DF150) or a snapshot could be used only through `zeros3` commands or a full copy. Now `zeros3 mount` (and `serve -mount`) shows
either as a directory to any Linux program: read-only and pinned, or, for a tree, writable. Section 16zb of `zeros3.go`, no new format.
Contributor to DF163. Pin research/next a09ef74d. The files, hashes and what ran on them are in STATE.md.

## Protocol, and why
FUSE, spoken directly to `/dev/fuse` (Linux's `fuse.h` 7.39 and libfuse 3.16's helper protocol were read). NFSv3 needs root on every
client and this kernel has no client to test; WebDAV and SFTP lose inode numbers, unlinked open files and mappings, and need their own clients.
DF150's map is keyed by inode number, so the kernel's node numbers are the tree's: no table of paths, stable through renames and remounts.

## What was built
- **Pinned mounts** cache names, attributes, listings and pages without a limit and need no open requests, because nothing can change.
- **Chunk-wide fills.** A short read proves a whole chunk; its other bytes go to the page cache too (`FUSE_NOTIFY_STORE`).
- **Writable mounts** hold the tree's one writer, with the kernel's write-back cache. `fsync` commits the whole tree, else every 5 s and at the
  end; a crash leaves the last commit. The generations made on the way are removed again.
- **`copy_file_range`** shares chunks (`copyRange`), so `cp` stores no data.
- **Snapshots** appear exactly as `snapshot export` writes them, with its refusals.
- Native changes: DF150's operations split into path and inode parts; a commit stages its root beside the chunks' barrier instead of after it;
  new inodes belong to the user who made them (before: owner 0, so an ordinary user could not write to an own tree).

## Held-out results (code/HOLDOUT.md fixed before fetching; medians of 3 interleaved rounds; all in raw/held.md)
Cold page cache, ms. Every arm returned the same bytes. The S3 mounts used a local ZeroS3 server; tree and snapshot read the store directly.

| | ext4 | tree (A / B) | snapshot | rclone | mount-s3 |
|---|---|---|---|---|---|
| Django, 6,919 files: read all | 914 | 1434 / 1318 | 1516 | 10534 | 10565 |
| list and stat all | 249 | 452 / 422 | 410 | 1839 | 3589 |
| pyarrow, 141 MB: read all | 402 | 636 / 604 | 628 | 1844 | 1379 |
| 4000 random 4 KiB reads | 239 | 247 / 235 | 237 | 16782 | 8185 |
| 20,000 random files + 300 MB: read all | 2378 | 3355 / 3539 | 3803 | 29594 | 21286 |
| random reads there; sequential | 236; 139 | 998 / 951; 337 | 822; 367 | 21981; 1000 | 10659; 353 |

| writable (Django; pyarrow alike) | ext4 | tree (A / B) | rclone, `--vfs-cache-mode writes` |
|---|---|---|---|
| unpack 6,919 files | 242 | **3230 / 3505** | 18266 |
| 3000 small files | 54 | **767 / 754** | 4178 |
| rename the directory | 0.1 | 0.6 / 0.5 | 12033 |
| write 200 MB; 5000 random 4 KiB writes | 267; 177 | 718 / 759; 182 / 186 | 598; - |
| copy 200 MB | 84 | **10 / 11** | - |
| `fsync` p50, us; SQLite, 20 transactions | 84; 170 | **1379 / 1423**; 277 / 288 | - |

- Claims: 2, 3 and 5 held. Claim 1 (at most 1.6 times ext4) held for reading all in order (1.44 to 1.58); with four readers `libs` came to 1.57 and 1.63.
- 4: creating files costs 14 times ext4. An answer takes 2 to 8 us, but each of 7 to 9 requests per file wakes two threads. Use `tree import` for bulk.
- `git add` and `commit` of pyarrow: 1.4 times ext4. The Django git row is void: the harness unpacked it with foreign owners and git refused.
- Memory: 47 to 138 MB pinned, 70 to 184 for snapshots, up to 222 writing.
- Development data (raw/dev.md): chunk-wide fills cut random p50 from 130 to 18 us; 512 KiB readahead cut sequential reads by a third;
  the overlapping barriers cut fsync p50 from about 1060 to 870 us.

## Tests
The same random system calls run on a mount and on ext4: results, errno, bytes and link counts must agree, and the committed tree is decoded by
DF150's independent reader. Others: killing the server, threads beside online maintenance, requests without a kernel, old kernels, fuzzing. raw/tests.txt.

## Limits
- Linux 4.20 or later; tested on one kernel (6.18), root and unprivileged. Without root it starts the system's `fusermount3`, the engine's only subprocess.
- `sync(2)` does not commit: Linux does not tell a FUSE server. No xattrs, ACLs, devices, preallocation, access or change times, `SEEK_HOLE` when writable.
- One writer per tree, on one machine. A separate read-only mount beside a server holds back its deletions; `serve -mount` does not.
- A process must not map or poll files of a mount it serves itself. Crash tests kill processes; power loss was not tested.

## For DF163
- New: commands `mount`, `serve -mount` and `-mount-rw`; section number 16zb; `Store.Mount`, `Mount.Wait/Shutdown/Abandon`. No format, feature or HTTP route.
- Changed in shared code: `publishRoot` is now `stageRoot` + `publishStaged` (volumes too); `FileTree.commit`; `ftNew`. The interface `mountFS` is all a further source needs.
- To regenerate: source map, `rgProducerSource`/`rgProducerSums` (not run here). Costs of the 13 new names: raw/tests.txt.
- The kernel tests use a private mount namespace. Where `/dev/fuse` is missing they log NOT TESTED and pass, so read the log before relying on them.
