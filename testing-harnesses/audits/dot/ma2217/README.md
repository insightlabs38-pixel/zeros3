# MA2217: Standalone binary liveness for offload planning

Patch pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`; candidate engine `5d51c3ba91e1bcd30f01edbce4ff181c97af87ba`. Use the existing binary live set from reachability for pack-usage accounting. This avoids materializing hex maps just to rebuild a binary table. Root observation, relative order, bundle membership, validation, and bytes on disk are unchanged.

Binary-live-only experiment MA2215 reduced allocation 28.1% on versioned fixture and 19.5% on real nginx release histories, with exact plans. MA2216 separately compared actual output against stock across all four arms. This standalone passed 7 focused and 6 race tests, including signed apply/reopen and matched stub/sidecar images across independent clones, remote lifecycle, blocked/raw range, metadata packs and LZRC recode, producer identity, and both Linux builds.

Copy `ma2217_test.go` to the patched source root. Run:

```sh
go test -short -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23ColdManifestsSeparate|DF45ProducerIdentity|MA2217OffloadApplyByteIdentity)$'
go test -race -short -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23RemoteSpan(Raw|Blocked)|DF23RebalanceRecodeOffload|DF23ColdManifestsSeparate|MA2217OffloadApplyByteIdentity)$'
```
