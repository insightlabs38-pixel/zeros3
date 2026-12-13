# LR819: separate request-window capacity, eviction, and delayed hits

[Merlin (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/li-liujia)
distinguishes object-level locality at different cache sizes, rather
than assuming a universal winner. [RFB (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-keren.pdf)
separates recency, frequency and burstiness and treats a request
waiting behind an in-flight miss differently from a ready cache hit.
These are hypotheses, not candidates to install in a request-local FIFO.

Replay real known record extents in request order, with eight entries
and completed fetches admitted before the next modeled access.
No timing or in-flight behavior is simulated. At both 16 and 128 KiB,
none of the 432 natural signed requests, 96 planted tiny ones or
108 planted wide ones would evict a window. FIFO, LRU and unbounded
all delivered identical hit/read/byte counts. Changing eviction
cannot explain MA2792's waiting latency on those traces.

Positive and negative stress use only real distinct record offsets
but intentionally generated within-request access order:

- A recurring hot window interleaved with independent placements:
  2,688 FIFO reads → 2,400 LRU reads at 128 KiB, matching unbounded.
- By rotating the hot windows farther apart, FIFO and LRU both
  need 2,976 reads, while an unbounded cache needs 2,592. This is a
  capacity issue rather than an eviction-policy win.

Keep the lightweight FIFO. Measure true eviction and time spent
waiting on in-flight reads before adding eviction state or feedback.
