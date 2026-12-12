# MA2218: Qualify typed root observation with binary liveness

Apply `df81-offload-binary-plan.patch` to pinned DF81 commit `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Engine blob `0360170fd550b560797f00ffa1d8bbdb37f70ebb`. This is the combined offload-planner patch; MA2217 is the simpler binary-liveness-only alternative. Observe already-validated manifest digest bytes directly, preserving ordered traversal in all existing categories. The ordinary observer API and multipart refs remain supported; no wire format, ownership rules, reachability thresholds or producer digest changed.

In MA2215, the two optimizations saved 46–55% planning allocations on the two initial fixtures. The exploratory observer differed in its sort guard; this clean candidate explicitly preserves the original sorted traversal. MA2216 established exact dry group and applied stub/sidecar content in the four exploratory arms. This candidate passed 7 focused tests, 6 race tests, signed apply/reopen with identical artifacts across independent clones, producer identity, and both Linux builds. No full-suite or general upload-latency claim.

Add `ma2218_test.go` to the pinned patched source:

```sh
go test -short -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23ColdManifestsSeparate|DF45ProducerIdentity|MA2218OffloadApplyByteIdentity)$'
go test -race -short -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23ColdManifestsSeparate|MA2218OffloadApplyByteIdentity)$'
```
