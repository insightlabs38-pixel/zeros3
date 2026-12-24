# Held-out inputs and rules (written before any of them was fetched or read)

Development used only Go's source tree, one concatenation of Go's tools, and tarballs of four Go packages.

- Inputs: `code` = the Django 5.2 source release; `libs` = the pyarrow 21 wheel for CPython 3.13 (few files, large shared
  libraries); `adverse` = 20,000 files of 1 to 8 KiB and one of 300 MB, all random bytes from seed 1610.
- Read arms, interleaved, three rounds, page cache dropped before every workload: ext4 (a copy), `tree` mounted twice under two names
  (A/A), and on one ZeroS3 server's bucket with the same files: `snapshot` mounted by this work, `rclone mount` (1.76.1, no cache on disk,
  directory cache 1 h, no `--modtime` lookups) and `mount-s3` (1.26, metadata kept for ever). Workloads: code/bench.py.
- Write arms, same rounds: ext4, `tree -rw` (A/A), `rclone mount --vfs-cache-mode writes`. Workloads: code/wbench.py. rclone has no durable fsync
  and no links, so those rows are not compared with it.
- Every arm must return the bytes of the source (digests in the rows). A row that fails is reported as such.
- Claims to test: (1) a tree mount reads files at no more than 1.6 times ext4's time on `code` and `libs`; (2) it lists and stats at least 3
  times as fast as both S3 mounts; (3) the snapshot mount beats both S3 mounts on reading everything and on random reads;
  (4) creating small files costs more than 5 times ext4 (a known negative); (5) `cp` inside a tree mount stores no data and is at least 5 times
  as fast as ext4's.
