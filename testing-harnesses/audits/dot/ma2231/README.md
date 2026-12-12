# MA2231: Count real local pack reads by offload phase

Instrument valid-source applies on pinned DF81. ReadAt counts bytes supplied by the local pack files, not cold block-device I/O. Independently require complete remote object readback and exact original objects. This is a census, not an A/B change.

| Source fixture | Pack bytes | Local naming | Local upload input | Local identity | Local read-index build | Origin bytes verified |
|---|---:|---:|---:|---:|---:|---:|
| Raw, 12 packs/7 objects | 11,792,453 | 11,792,453 | 11,792,453 | 960 | 23,552,233 | 11,793,367 |
| Native cold, one pack/object | 1,558,680 | 1,558,680 | 1,558,680 | 80 | 1,619,560 | 1,558,680 |

About 4.00× local source bytes in the measured raw phases and 3.04× in the native one (excludes final stub-tail copy and the separate origin readback). For the raw index pass, the file supplies the full pack body for proof and most payload bytes again for block digests. This is worth testing, but the retained hash/digest checks are necessary. Start with a bounded singleton upload buffer that already exists for small PUTs; leave larger or bundled cases unchanged.
