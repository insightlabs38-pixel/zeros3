# MA2237: Direct bounded proof preparation for small bundles

Compare stock, bounded singletons, all small objects (body <=4 MiB, <=16 members, single-PUT path), and the latter with an intentionally tiny 2 KiB retained-index cap. Ordinary cap is 256 KiB of index backing. A rejected retained proof falls back to the original post-origin-verification local index build; same record verification and origin HEAD/full readback. Keep the original byte layout and pack grouping.

All 60 applies matched exact stock stub/sidecar hashes, full origin verification and reopened object data, including native LZRC history. Mixed fixture had seven actual objects, including three multi-member bundles:

| Mixed lane | Buffered | Local bytes supplied | Paired alloc / wall |
|---|---:|---:|---:|
| Stock | 0 | 47,138,099 | 1.000 / 1.000 |
| Singletons only | 4 | 35,346,454 | 1.003 / 1.060 |
| Small bundles too | 7 | 11,792,453 | 1.026 / 0.996 |
| Forced 2 KiB metadata cap | 7 | 34,091,992 | 0.983 / 1.181 |

The candidate reduced logical local pack bytes 75% in the mixed fixture, but allocation and wall improvements did not reliably follow. Peak retained index backing observed there was 7,936 bytes in the ordinary cap mode and 1,792 in the forced cap mode, with six forced drops. Forces real fallback without changing pack bytes or injecting errors. MA2238 checks applicability on release archive histories; do not broaden defaults from this synthetic placement fixture.
