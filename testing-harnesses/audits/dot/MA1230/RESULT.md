# MA1230: persisted disk-frame portfolio

**Outcome: qualified as a combined opt-in port, not a policy change.** Compose the MA1208 cache-write frame and the MA1216 cold failed-probe frame cleanly on DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. Cache-hit bytes keep their existing independent ownership. This changes neither the persistent frame format nor cache admission, charge, or borrowing policy.

Both the standalone patch and MA1208 add-on apply at zero fuzz and recreate native source SHA-256 `be64c8e3a54585e1666218da115d26d7494d0116656a0073382d2345f91593c4`. The producer-key diff was empty. The same ten focused tests passed normally and under the Go race detector: both actual signed cache-frame and sparse probe tests, byte-for-byte slot frame, hit ownership, DF22 offload/read/recall/collect, DF23 restart/corrupt/torn/eviction, and DF45 producer identity. Both Linux amd64 and arm64 no-CGO builds passed on Go 1.27.0.

The original independent MA1208/MA1216 receipts characterize allocation tradeoffs. We did not rerun a paired portfolio benchmark, so no additive memory or throughput improvement is claimed, and this is not a full root-suite run. Port exactly one of the included patch forms, never both. The tests referenced by the runner are the previously published MA1208 and MA1216 qualification sources.
