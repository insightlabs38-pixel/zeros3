# MA1262: close unblocks the caller without releasing a source in use

MA1260 isolates ownership, not the complete net/http Body contract:
a Body.Close should unblock a caller waiting in Read even when the
source ReadAt has not finished. Test a fixed-size per-attempt bounce
buffer and two channels of ownership. A producer holds the buffer
during native ReadAt; the consumer copies from it and acknowledges
before it can be reused. Keep a separate drained signal for the file
owner. Compare blocked-close and normal short/exact-end replays under
race. No engine or transport integration. A stuck local source can
still retain its lease; don't imply arbitrary source I/O is cancellable.
