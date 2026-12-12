# LR613 source notes: short inventories and exact membership

- [CoFS, FAST ’26](https://www.usenix.org/system/files/fast26-wang-li.pdf),
  §§3.1–3.4: image-time membership is fixed, so dense metadata array
  positions can be computed by perfect hashing over known keys. ZeroS3
  root names may change between opens; importing the static structure
  would require explicit epochs and exact fallback, and would change
  publication economics. The limited transferable idea is avoiding
  repeated path probes by enumerating a cheaply bounded candidate set.
- [RubikFS, FAST ’26](https://www.usenix.org/system/files/fast26-huang.pdf),
  §§2–4: offline grouping can improve compressed storage, but metadata
  and decompression locality are separate from payload compression ratios.
  This supports measuring directory metadata separately, not treating
  the logical root count as physical filesystem traffic.
- [RASK, FAST ’26](https://www.usenix.org/system/files/fast26-zhao.pdf),
  §§3.3–3.4, 5 and 7: coalescing keys is attractive for broad updates;
  overlap, fragmentation and sparse writes limit the simple estimate.
  Representation UUIDs have no useful natural adjacency; avoid changing
  names to gain compression or inventing range metadata from UUID traces.

Test question: On a stationary directory, when is bounded enumeration
less work than attempting every live manifest path? Compare the same
set of exact hits in a fresh directory and after an 8,192→128 retirement.
Measure ext4-accounted directory bytes, process CPU and timing, not block
device reads. A result here does not authenticate a root, prove snapshot
membership across publication, or justify a new persisted format.
