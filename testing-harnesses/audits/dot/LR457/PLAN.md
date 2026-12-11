# LR457: source proof, caller cancellation and heap use are separate

The [Go HTTP Request contract](https://pkg.go.dev/net/http#Request)
allows Body.Read and Close to overlap and expects Close to unblock a
waiting reader; [Client.Do](https://pkg.go.dev/net/http#Client.Do)
can return before the transport closes the request body. The
[ReaderAt contract](https://pkg.go.dev/io#ReaderAt) permits independent
parallel positional reads, but does not grant cancellation of an
already-running read. This distinguishes a synchronous file lease,
a request Body, and its eventual source-release signal.

ZeroS3's verified pack footer identifies the format-defined contents,
not the exact whole transport body including its footer. Neither that
identifier nor a remote ETag replaces the normal signed payload hash
and post-upload readback. A single owned PUT buffer allows exact proof
reuse (MA1257), though it retains the payload-sized heap allocation.
Reader-backed approaches can remain small in heap without promising
one physical disk pass. Do not introduce a signing dialect, persisted
digest field, mmap policy, or temp-file spool based on these tests.

MA1260 separates closed/read-drained semantics. MA1262 adds bounded
handoff ownership and a promptly cancellable caller; MA1264 checks
ordinary Go HTTP cancellation on loopback. If a native filesystem
ReadAt itself stalls, a file owner still cannot release the lease
until that actual native read settles.
