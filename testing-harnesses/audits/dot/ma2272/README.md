# MA2272: Exact repeated manifests in a full similarity-index rebuild
Apply from integrated DF82/DF83 `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`,
Git engine blob `649a7525f33c60466fbab33a24e5dac106814c97`.
Result `6dd7db71e7557f8786932b05028be90f973151dd`. No other sketch
or remote patches included.

In the exclusive full-rebuild path, after native UUID ordering, remove
adjacent manifest references only when UUID bytes and full manifest digest
both match. Different manifest claims remain independently checked.
Snapshot/namespace fences, refresh counting/liveness, source content
verification and format are unchanged. The real build method uses the change;
test oracles pin only the staging clock for exact paired file comparisons.

| Fixture | Manifest visits | Paired CPU | Paired allocated bytes |
|--|--:|--:|--:|
| Stable snapshots | 1,664 → 128 | 0.625× | 0.664× |
| Rolling snapshots | 2,048 → 512 | 0.806× | 0.748× |
| Distinct manifests sharing bodies | 128 → 128 | no reliable claim | 1.000× |

All 30 paired native stages kept identical ordered catalog/run bytes.
Full stage activation, normal snapshot pin/refresh, and native restored
current data were checked. Stable CPU improved 5/5, rolling CPU 3/5;
both allocated less in 5/5. The direct positive guard retains different
digest claims as well as different UUIDs. See focus/race/Linux receipts.
