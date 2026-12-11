# MA1693 | Qualified request and reachability-worker scratch bundle

Pinned DF77/78 commit `6f3505b4ce112793e6ea6245bd2485b0f8933416`, source blob `4eda202b6796f965c3d532772ecff10648ae3a61`. Apply the full patch to that pin, or the incremental patch to exact qualified MA1681 source.

Retain the LIST improvements and lend the existing capped stored/decoded scratch to each private manifest-analysis worker. This does not skip any load, record/header check, digest, table/codec validation or error fallback. Reachability verdicts own all digest and length bytes before a worker starts another read; neither buffer survives the worker. No new cache or disk setting.

Eight focused tests, seven race tests, both Linux builds and exact zero-fuzz replay against both inputs. Tests include independently re-read manifests, full retained verdict equality under four concurrent scanners of raw and compressed stores, stock reference/liveness and signed survivor controls. Producer checksum table unchanged.

[MA1690](../MA1690/RESULT.md) prices the change in worker scratch with actual distinct live records: 18–32% fewer allocated bytes across the tested dense, historical and recompressed stores. Warm CPU is mixed in the recompressed case. This patch does not include the separate dry-walk or root-enumeration changes.
