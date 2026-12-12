# MA2198: Skip discarded full-chunk span planning

Standalone patch against DF81 commit 4074ce8cc838b1dfee37962979978d1adcefa1ea (baseline engine blob 35aa81b3156f777d4d929b35fd3ea93998caff60). Zero-fuzz application validated. Prefetch now calls the verified span/index planner only for chunks that are partially covered. A fully covered chunk already uses the entire stored record, so retrieving and materializing the position of its internal blocks does not change the emitted range. No decoded cache, hashing, wire format, codec, or prefetch policy changes; no lean-table code in this standalone patch.

MA2195 observed 372 eliminated full-object block-table parses per 12 signed whole reads. This clean candidate passed 7 focus tests, 6 focused race tests, exact signed cold and warm whole/range checks (110 in each mode), producer identity check, Linux amd64 and Linux arm64 builds. Endpoint latency is not claimed from this qualification. MA2200 is a separate exact cold origin-plan comparison.

Apply `df81-remote-prefetch-whole-skip.patch`, copy `ma2198_test.go` to the repository root, and use Go 1.27.0:

```sh
go test -short -run '^Test(B5BlockedRoundTrip|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23DiskCacheRestart|DF45ProducerIdentity|MA2198SignedBlockedPrefetchPlanning)$'
go test -race -short -run '^Test(B5BlockedRoundTrip|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23DiskCacheRestart|MA2198SignedBlockedPrefetchPlanning)$'
```
