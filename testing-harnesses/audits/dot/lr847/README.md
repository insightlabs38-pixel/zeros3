# LR847 · Namespace page admission during long scans

[AdCache (EDBT 2026)](https://openproceedings.org/2026/conf/edbt/paper-89.pdf)
found partial admission useful for long scans, but also found a strong
block-cache baseline on short scans. [Group Cache (SIGMOD 2026)](https://people.iiis.tsinghua.edu.cn/~huanchen/publications/group-caching-sigmod26.pdf)
keeps minimal groups and separates lookup order from recency contention.
[Keren et al. (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-keren.pdf)
add a distinct issue: a miss may already be in flight. This replay tests
admission, not fetch sharing, scheduling or latency.

The same 16-shard hash, byte caps and page IDs were used across arms.
Page shape is estimated using DF94 framing and restart spacing, names
from four exact curl/CMake tarballs, and fixed 88-byte synthetic payloads.
The trace repeats those shapes to model a larger namespace; traffic is
synthetic. Run `sha256sum -c lr847/archive.sha256` and
`python3 lr847/replay.py` from the audit root.

Across 16 lanes, an always-on head-only policy reread 6.47–7.21× as many
bytes when a repeated sweep fit. Second touch cut that penalty but still
read 1.69–1.78×. A guard that knows a sweep's planned size kept fit and
short controls exact by retaining stock admission. For known oversized
sweeps, it cut modeled foreground misses by 80–82%; total bytes fell
7–8% in repeated oversize lanes but increased 5% in the isolated 8 MiB
lanes. This is not an engine timing or physical disk measurement.

Hold a global change. A native candidate must have a real caller-provided
span, not infer scan intent from sequential traffic. Verify identical
physical page bytes and corruption checks before testing any maintenance
caller's latency or altering its page-cache policy.
