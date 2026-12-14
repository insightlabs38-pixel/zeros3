# MA3183 · Qualified bounded background piece reuse

The [standalone patch](sealed-df9596-bounded-background-piece-cache.patch)
reapplies and reverses exactly on DF95/96 engine
`f116e8feb7e5f94ae39034b7d017d6f2b774aee7`. Candidate
`c82d7dbd09687ced03e60596f3b075cbefed404f`.

Only whole background authority deltas at least 16 MiB are eligible.
At most two live readers per Store get 4 MiB extra piece capacity
each; all others keep the 8 MiB cap. No serving-cache fill, persisted
state, wire change or checksum shortcut. This bounds **active logical
piece payload uplift**, not process RSS.

The native gate opened three real archive readers while issuing an
exact signed foreground range; the third reader and background ranges
stayed at 8 MiB. It confirmed an early close returned the slot and the
next reader could reuse it. Three full readers returned the original
archive bytes in each phase. Seven normal and seven race groups
passed (including the existing no-fill checks), plus Linux amd64 and
arm64. [MA3180](../ma3180/README.md) and [MA3182](../ma3182/README.md)
measure the isolated cap effect on curl and libarchive; do not
generalize their memory or throughput to the whole optimizer.
