# MA2919 · Qualified suffix-only authority refresh

**Select independently on closed DF91.** An already-open peer
reads from its last validated frame boundary on ordinary growth,
not from the group's beginning or the previous visible length.
Use one scanner with absolute-offset reporting; preserve the
full-file path for shrink or an unusable cursor. CRC, format,
locking, error/retry and ordering rules for new frames are intact.

[MA2916](../ma2916/README.md) measured roughly 0.94 MB→96 B
returned per monitored external update, not whole-request or disk
throughput. The clean patch passed 322 exact signed responses
per normal and race run, including real interrupted writes,
observed truncation, committed replacement and native rollover.
Eleven focused normal and race groups cover the native scanner,
real cross-process and online lifecycle, faults and producer.
Both Linux builds passed.

Apply `sealed-df91-bounded-authority-tail-refresh.patch` to
original DF91, not another standalone source stamp. Reproduce
with `bash ma2919/run.sh`; exact log markers in `raw/byte-proof.txt`.
