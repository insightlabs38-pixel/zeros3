# 380: Current native tiny publication-unit manifest-overlap accounting
Held conditional old DF101 idea, current exact DF151 source 41fabe8c60e7769a411d3dde0321347790e42840. Actual native owner-created 384 tiny object roots per lane (256 first keys,128 overwrites), native authenticated unit collection, native frame checks, exact root manifest lookup and verified metadata equivalence, exact native canonical payload reconstruction. All current objects exact and native deep verification pass. **Offline size accounting only:** no new unit format, authentication change, redo code or recovery bypass. A conservative proposed reference charge keeps exact manifest identity, bucket/key, full predecessor metadata and existing frame/unit overhead; count only redundant fields that verified current manifest could provide.

| Actual object size | Actual unsealed unit bytes (384) | Model reference bytes | Modeled savings |
|---|---:|---:|---:|
|1 KiB|98,048|90,752|7,296 (7.44%)|
|4 KiB|98,048|90,752|7,296 (7.44%)|
|16 KiB|98,560|90,880|7,680 (7.79%)|

All384 actual compact PUT payloads per lane canonical,128 with predecessor. No fallback. At1KiB this is19B per PUT or1.86% of raw logical object bytes, not a claimed whole-store improvement. The current compact journal already eliminates much duplicated overhead. By itself the estimated saving does not justify changing recovery/authentication format. Keep separate from F35 cross-request grouping, dead-unit reclamation, sealed history and larger publish-unit architecture. Future proposal must measure actual physical cost and retain full native binding/recovery semantics.
