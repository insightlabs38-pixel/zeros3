# MA3177 · Qualified retained-version point read patch

The [standalone patch](sealed-df9596-retained-version-point.patch)
reapplies and reverses with zero fuzz on DF95/96 engine
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Candidate
`f2a5735201a4c816f6fb97d87121c04f26f69e4e`.

The clean path pins an immutable generation before releasing Store.mu
and keeps full decoding and manifest verification. An independent
signed run preserved all 240 old-version replies while 12 same-key
writes and four consolidations completed, and checked the final current
body. Fourteen focused and fourteen race groups passed; both Linux
amd64 and arm64 built. MA3173's controlled stall separately proved the
lock was released; this is not a latency or throughput claim. No
routing, authorization, on-disk, version-selection or reply change.
