# MA4546: coalesce overlapping verified offload-index parses

A 768-record native pack produced a 135,184-byte read index. In the
deliberately overlapped 24-reader test, the unchanged engine performed 24
local read-and-verify jobs (3,244,416 bytes); the instrumented candidate
did one (135,184 bytes), in both normal and race runs. Both returned exact
entries and no additional read on the warm control. This is file-read
demand, not disk-device traffic, remote bytes or WAN latency.
The path and expected digest form the key. An unrelated key completed while
the first leader was paused; when that leader failed, a follower independently
retried and verified the genuine file. The bounded table only publishes
success and does not hold the cache lock across I/O or wait. Admission, cache
charge, hash and reader fallback are unchanged.

The clean one-stamp patch passed the same focused normal/race entries,
linux/amd64 and linux/arm64 builds, and an exact inverse to DF117/118.
The clean run's displayed zero read counters are uninstrumented placeholders;
use the paired probe receipts for the observed counts.
