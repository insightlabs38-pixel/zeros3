# MA2638: bounded heap for plain PUT's seekable signed body

The ordinary fallback buffers the entire local file so it
can compute the signed digest before sending and replay the
same body. A prepared temporary file gives the same data and
signature input, using bounded Go heap but as much temporary
disk as the file. Compare exact capture and sink against
the stock read/hash path with curl and CMake releases,
including the larger decompressed tar. Check that a rewrite
after capture does not affect the sent bytes.

This is a storage/heap microbenchmark. It is not a claim of
HTTP compatibility, cold disk speed or end-to-end latency.
A native candidate must keep declared Content-Length, exact
seekable replay, signature verification, private mode and
cleanup; failure to stage should fail before the remote PUT.
No default or endpoint behavior is changed here.

All 63 paired arms preserved exact bytes and captured digest.
The 84,152,320-byte expanded CMake file allocated ~84.2 MB
for the heap-backed body vs ~165 KB for the staged body.
It consumed 84.2 MB of additional scratch while the body was
live. The bounded lane took a ~151 ms median through the
matching hash sink compared with ~110–117 ms for the two
stock controls; it is a resource trade, not a speed win.
The captured bytes survived a local rewrite after staging.
