# MA1882: One-pass parity capture reduces allocation but has a modest CPU effect

A staged experiment compares MA1880, reusing the verified stream via an
io.Pipe, and directly capturing spans during the verifier's existing read.
All 24 sidecars and whole restored packs matched exact independent
digests. The original structural and per-record checks still gate
publication; the local-path prototype is not a production patch.

| Pack | Generation CPU, stock / pipe / direct | Generation allocated MB |
|---|---:|---:|
| 9 MiB | 26.67 / 27.26 / 26.07 ms | 3.43 / 3.43 / 2.38 |
| 33 MiB | 95.95 / 97.23 / 91.46 ms | 3.43 / 3.46 / 2.41 |

Medians of four rotated repeats. Direct capture avoids a sequential
source-body replay, not necessarily a device read when the file remains
cached. The pipe arm did not earn a place. The direct arm needs held-out
physical read accounting, with no change to published format or defaults.
