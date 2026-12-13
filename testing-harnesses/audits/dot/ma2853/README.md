# MA2853 — Qualified closed-pack signature prefilter

Independent patch for the pinned `690e79c4` engine. At 4,096 or more
descriptors, a qualifying sealed insertion can build an eight-byte
signature column, then compare the full pack ID, physical tier and
live bit on signature matches. An open insertion cannot create a
missing column. Published snapshot forks clip spare column capacity
before later append, so an old reader's state stays immutable.

Eight focused groups passed normally and under race, including
retired siblings, reused digest, active seal and native serial
publication/reopen. In both 4,096-pack runs, the exact final pack
inventory digest and all eight signed ranges matched the baseline.
The patch reapplies with no fuzz; producer closures were unchanged,
and Linux amd64 and arm64 builds passed.

[Patch](sealed-closed-pack-signature-column.patch) ·
[Byte proof](raw/byte-proof.txt) · [Builds](raw/build-artifacts.txt).
[MA2850](../ma2850/README.md) measured 35% CPU savings on the
serial physical workload, not end-to-end HTTP throughput.
[MA2852](../ma2852/README.md) held eager initialization under
frequent segment churn; no universal speedup is claimed.
