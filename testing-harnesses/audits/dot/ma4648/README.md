# MA4648: repeated true-ext4 backup accounting

Four balanced stock/scratch pairs used the pinned 1,047-file Go
source corpus and two exact prebuilt test executables. On all eight
runs, the signed 32-sample readbacks, verified remote bytes, inode
counts, and capture/linked/restore allocated regular-file blocks match.

| Phase | Median allocation reduction | Pairs with less Go allocation |
|---|---:|---:|
| Capture | 22.67 MB | 4/4 |
| Linked backup | 46.61 MB | 4/4 |
| Restore | 24.29 MB | 4/4 |

The earlier one-run +2 MiB restore page-dirty count did not repeat:
process write_bytes and cancelled_write_bytes matched in every paired
phase. Total written syscall bytes differed by no more than 24 bytes
across the entire local process, including its loopback traffic. Wall
time varied in both directions. These counters are not physical
device-I/O, and no general timing improvement is claimed.

Reproduce the figures with `python3 summarize.py`. The retry injected
the validated Go source root into both portable binaries; both original
verified build outputs were reused. The failed launch did not reach
measurement, so no completed experiment was rerun.
