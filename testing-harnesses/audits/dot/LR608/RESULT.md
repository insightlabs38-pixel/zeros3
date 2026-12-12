# LR608: Raw staging geometry depends on output size and record count

[ByteTier (FAST 2027 prepublication)](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf),
§§4.1–4.2, uses different batching units in its foreground and background
paths. [The Price of Random Access (September 2026)](https://arxiv.org/pdf/2609.16731)
separately evaluates compressed block granularity, with its one-corpus
limitation stated explicitly. [Functional Decomposition (CIDR 2025)](https://www.vldb.org/cidrdb/papers/2025/p19-prammer.pdf)
likewise separates compression from selection granularity. None predicts
ZeroS3's storage or authorizes a different durable-write design.

This model follows DF79's raw planPackBatches and stage-window gates for
an exclusive carry with more than one maintenance worker, one layout
group and 576 live records. The planner charges the 44-byte header,
whereas the tested v2 output actually writes a 16-byte header, 52-byte
index entry and 80 fixed bytes per pack. Output counts and lengths
reconcile exactly with the matching MA1833, LR605, and MA1841 receipts.

| Record layout / target | Output packs | Payload in serial leg | In borrowed parallel windows |
|---|---:|---:|---:|
| Fixed 64 KiB / 12 MiB | 3 | 0 | 37.75 MB |
| Mixed 8–256 KiB / 12 MiB | 5 | 57.30 MB | 0 |
| Same mixed / 192 MiB | 1 | 0 | 57.30 MB |
| Fixed 256 KiB / 12 MiB | 12 | 150.99 MB | 0 |

Thus a 12 MiB target can avoid parallel windows on every wide record even
with many megabytes to carry: the gate counts rows, not bytes. Prefer
testing owned scratch reuse in the existing serial leg rather than changing
pack layout to force parallelism. The short 8 KiB fixture remains below
the borrowing gate. Modeled pack lengths are not disk allocation or I/O
measurements, and changing target sizes can change future reclamation.

Reproduce: `python3 model.py >layouts.csv`.
