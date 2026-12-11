# MA1529: keep offload reachability in its binary form

At DF71/72 (`7f46a23d99a45afe261c205eeb7067023cfeaf32`), offload
builds hex-string live-chunk maps then decodes them in pack usage.
The scan already built the needed binary tables. Test only the
consumer path: the same root observer and pack planner still run.

Paired native dry runs, each checking complete ordered groups,
all pack-usage fields, kept metadata and the whole report. Four
alternating pairs per lane, 32 exact total. Target offload selection
includes full selection and the capped plan with pending bytes.

| Fixture | Configuration | Median allocated bytes stock → binary | Paired wall ratio |
|---|---|---:|---:|
| Actual curl source tree + original .tar.gz | single | 2,309,696 → 1,709,136 | 0.84 |
| Same | bundle policy | 2,309,560 → 1,709,160 | 0.79 |
| 48 arrival packs with history | single | 725,228 → 531,584 | 0.70 |
| Same | bundle and 9 MiB cap | 730,408 → 536,728 | 0.71 |

Release tree alone had a single metadata-only cold pack and produced
no offload plan. Adding the real release archive produced one
eligible data pack alongside the protected metadata pack. History
case had 48 eligible packs and one protected pack; the capped run
selected 7 and left 41 pending. Timing individual pairs varied, so
the portable result is the 26–27% allocation decrease, not a global
offload speed claim.
