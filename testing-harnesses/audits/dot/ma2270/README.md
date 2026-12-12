# MA2270: Check immutable root compaction against rolling snapshots
Integrated DF82/DF83, engine `649a7525f33c60466fbab33a24e5dac106814c97`.
128 current keys in real stores. Compare full build with or without
adjacent exact UUID+manifest-digest compaction after the native root sort.
Stable and rolling cases use twelve native snapshots; rolling changes a
quarter of the keys at each step. Body aliases under distinct manifests
form a third control. A pure equality guard retains different digest
claims even where the UUID compares equal.

| Fixture | Manifest visits | Distinct content entries | Paired CPU | Paired allocated bytes |
|--|--:|--:|--:|--:|
| Stable snapshots | 1,664 → 128 | 128 | 0.745× | 0.684× |
| Rolling snapshots | 2,048 → 512 | 512 | 0.803× | 0.713× |
| 128 distinct manifests sharing 16 bodies | 128 → 128 | 16 | too short/noisy | 1.000× |

All 30 actual builds retained byte-identical native catalogs and runs, and
final activation/current restore matched exactly. In rolling and stable
fixtures both CPU and allocation improved in all five pairs. Identical
body bytes alone are not grounds for skipping a distinct manifest.
The follow-up standalone qualification is limited to full similarity
builds while the exclusive store lock is held.
