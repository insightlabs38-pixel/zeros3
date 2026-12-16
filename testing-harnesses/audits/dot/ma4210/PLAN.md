# MA4210: bounded ZN7 window dispatch and payload address walks

Two independent old loops traverse unrelated window metadata:
ReadRange scans all windows of every intersecting tensor; decodeWindow
resums payload lengths from window zero for each dispatched index, including
whole reconstruction. Clip dispatch directly to the intersecting index interval.
Store one checked int64 payload start per 64 windows in the parsed directory;
at most 63 additions per address, no extra payload input, unchanged serial bytes
and digest. Small tensors need no offset allocation. Do not derive any offset
before checking the lengths. The directory cap bounds the restart index.

Test old/new payload addresses with exact observer equality and an actual
authenticated virtual container beyond 4 GiB, first/last/partial window and
stride boundaries, a native two-tensor encoder fixture with gaps and thousands
of unaligned ranges, whole reconstruction, signed model history and quantized
retention. The six paired in-memory decode microbench panels are not whole
object or service latency. Preserve pristine-owner forward/inverse and Linux
amd64/arm64 builds.
