# MA1268: full-buffer-first reduces mixed idle heap, not total allocation

Keep the incumbent charge and test two responses to MA1266: clip
only <=512 KiB, or try a pooled full-size buffer before allocating a
clipped one. Same physical packs, authenticated child origin, and
three crossed groups each for shape-changing and short-only
workloads. Every full pack digest matched. Within each workload all
four arms fetched exactly the same GET count and bytes.

| Mixed native median (MiB) | Stock | Three clipped classes | Clip only short | Reuse full first |
|---|---:|---:|---:|---:|
| Peak active slabs | 64 | 56 | 64 | 56 |
| First-idle-GC heap above start | 68.2 | 88.2 | 76.2 | 60.2 |
| Total client allocated bytes | 74.8 | 112.8 | 90.9 | 100.8 |

On short-only sequences all three variants reduced peak slabs from
64 to 8 MiB with first-idle-GC heap around 8.2 MiB. Full-first
recovered the mixed retained-heap loss but still allocated about
35% more than stock there, and elapsed time was near parity. No
default. Test full-first with just the short class and a wide-first
holdout before deciding whether that compromise is simpler and useful.
