# LR457: qualify caller cancellation and source drain independently

[Go's Request contract](https://pkg.go.dev/net/http#Request) requires
a body that supports overlapping Read and Close, and [Client.Do](https://pkg.go.dev/net/http#Client.Do)
may finish before request-body cleanup. [ReaderAt](https://pkg.go.dev/io#ReaderAt)
provides independent offset reads, not cancellation of the native read.
[MA1260](../MA1260/RESULT.md) only established source lifetime; its
direct cursor is not a complete close-aware HTTP body.

[MA1262](../MA1262/RESULT.md) separated consumer unblocking from
the producer's real drain with a fixed scratch buffer, and
[MA1264](../MA1264/RESULT.md) showed why explicit context-to-close
bridging matters on the pinned ordinary Go transport. None of these
results can safely release an actually stuck native source before it
returns. The memory benchmark [MA1263](../MA1263/RESULT.md) is
positive-path only. Retrying or aborting a native S3 operation uses
different guarantees; qualify each before an engine port.
