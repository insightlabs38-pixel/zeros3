# MA1750: one-object availability does not need a store-wide inventory

DF79 engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. The copy/restore availability check looks up one body and walks its verified dependency closure. It does not use the authority inventory and diagnostics built for whole-store reachability. This trial splits context construction, without changing record loads, size/closure checks, component stat, or any fallback.

Seven interleaved pairs per fixture; each sampled operation runs 12 successful availability checks against the same real B5 authoritative body. A normal copy after every sampled row returned the exact expected full object.

| Fixture | Allocated bytes, old → closure only | Time ms for 12 checks |
|---|---:|---:|
| Ordinary B5 | 352,760 → 296,928 | 0.510 → 0.457 |
| B5 + 192 unrelated live pins | 2,106,472 → 296,912 | 5.431 → 0.354 |

This isolates the availability phase, not full copy/restore or handler latency. The larger fixture demonstrates that checks no longer scale with unrelated inventory here. Tests use healthy data and no changes to what a successful copy may publish. This is a test-only patch; MA1753 is the separate release qualification.

Apply the test-only diff and adjacent test to the pinned full Go package. Use the pinned source file as `../tmp/rev0-file0` (hash in raw/input.log). Run `go test -short -run '^TestMA1750AuthorityAvailabilityDoesNotNeedInventory$' -count=1 -v` serially.
