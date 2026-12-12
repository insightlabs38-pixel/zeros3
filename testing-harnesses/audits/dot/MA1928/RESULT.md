# MA1928: Same zero-span proof on dense data and physically sparse files

The two local ext4 files have identical 16 MiB of logical bytes,
including real nonzero windows straddling read boundaries. The dense
file allocated 16,777,216 bytes and the sparse one 20,480 bytes. Neither
variant uses hole metadata. Every scan consumed all logical bytes and
matched the independent full SHA and exact bottom-k result.

| File layout | CPU, MA1907→MA1926 | Wall |
|---|---:|---:|
| Dense written zeros | 46.97→20.93 ms | 46.75→20.77 ms |
| Physical holes | 48.59→21.00 ms | 48.21→20.95 ms |

Four rotated pairs each, warm/file CPU controls. Physical allocation
is a property of the fixtures, not a reduction from the patch. No
device-read or remote bandwidth claim. [LR616](../LR616/) records the
storage-vs-proof distinction.
