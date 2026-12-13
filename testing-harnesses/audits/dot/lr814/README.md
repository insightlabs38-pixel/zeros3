# LR814: cost of replaying a known prefix

[Tidehunter (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p3786-zablotchi.pdf)
uses explicit per-cell replay positions and replays its durable WAL
from a stored position after restart. [LavaLog (PVLDB 2024)](https://www.vldb.org/pvldb/vol17/p3799-jiao.pdf)
supports reading after a log sequence number and separates record
index persistence from log data. ZeroS3 already has an in-memory
last-valid-frame position. MA2763 tests using it for byte reads,
not just parsing, without changing persistence or ordering.
[LogDrive (OSDI 2026)](https://www.usenix.org/system/files/osdi26-vickers.pdf)
separates ordering and durability across remote stores; that
mechanism is outside the local shared-reader hypothesis here.

The model derives authentic 94–260 byte frame length traces from
three frozen native stores, then cycles unchanged lengths over a
single modeled active group. Only the growth branch of a shared
reader is measured: no sealing, whole-store reopen, physical disk
cost, or actual operations delayed. As initial validity moves to 90%
of a 1 MiB target, the last ~105 KB of frame appends cost 417–474 MB
of full-prefix bytes on the two object-history traces if observed
after every frame, versus one pass of ~105 KB. At every 128 frames,
the same two traces cost ~4.0 MB versus ~105 KB. Short pins have more
frames and thus more repeated prefix reads. In the cold 16 KiB
control with one observation, the difference can be just the header.

These are deterministic section-read byte counts, not wall time or
actual traffic to storage hardware. Do not extrapolate throughput
from the ratios or add persistence or a delayed-refresh policy.
