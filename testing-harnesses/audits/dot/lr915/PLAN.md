# LR915: isolate the signed pipeline splitter's CPU cost

LR914 whole-process CPU included exact signed readback, gzip,
and fixture setup. Instrument the actual DF103 ingest splitter
thread for the two compiled stock/direct arms. Keep the same
body, CDC behavior, pipelines, output checks and ordering.
Sample Linux per-thread CPU for that goroutine with identically
pinned execution in both experimental arms; keep process/PUT
wall stock counters as separate controls.

Use pinned raw ext4 and SquashFS plus constructed sparse
SQLite and inert ext4 gzip. Separate scanner/splitter CPU
from process CPU. A smaller splitter cost is not proof that
the whole signed ingest path is faster. No kernel feature
or runtime dependency should enter the production engine.

The initial getrusage prototype returned a zero delta for
fourteen short SQLite split batches, so its phase was rejected.
Use the Linux thread CPU clock at nanosecond resolution in
both arms; preserve the nonzero measurement and exact signed
result requirements. The initial partial log is not a zero-CPU
claim or a prefetch failure.

[A native clock probe](clock-probe.go) independently observed
128 out of 128 positive sub-millisecond CPU intervals on the
pinned compiler. This establishes clock resolution, not
ingest performance. The actual re-run still checks both
stock/direct signed fixtures and measured splitter work.
