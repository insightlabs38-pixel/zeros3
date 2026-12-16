# MA4210: bounded ZN7 window seeking with the same format

Range dispatch no longer scans skipped windows within an intersecting
tensor. Populate one checked absolute encoded payload offset per 64
windows during native directory parsing. The decoder sums at most
63 local lengths instead of restarting its walk at index zero for
every requested window. No wire changes, less directory work, no
separate offset allocation for tensors with at most 64 windows.

| Isolated authenticated in-memory decode | Stock median | Bounded median |
|---|---:|---:|
| 64-window control | 211 ns | 211 ns |
| 8,193-window early control | 216 ns | 209 ns |
| 8,193-window tail | 2,924 ns | 216 ns |

Six repeats per arm. Same one allocation and 80 B/op throughout. The
tiny 65-byte microbench isolates payload address calculation; it is not
whole-model or signed S3 latency. The position-only full-scan bound on
a 65,540-window tensor changes from 2,147,713,030 prefix additions to at
most 2,064,390 actual within-stride additions for that layout.

Exact old/new lookups included real 64-bit offsets above 4 GiB in an
authenticated virtual reader. A genuine two-tensor encoding checked
thousands of gap/unaligned reads and exact whole reconstruction.
Signed model history, retained source, and quantized controls passed
ordinary and race. One pristine producer stamp, both Linux builds
and byte-exact forward/inverse recorded with the patch.
