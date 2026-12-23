# 209: DF125 direct bundle import already implemented for new stores

**Resolved by current owner native implementation; no duplicate patch.** Exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d and engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. DF125-I4 proposed avoiding the temporary loose representation of imported bundle contents. Current owner importBundleFileWithPages detects a truly newly initialized store and calls selectImportFormat. Where new pack and segment format features are already declared and segments enabled, that selects the normal segment-level store before ingest, enabling exact direct packed payloads and inline manifest records. Existing stores, even empty level1 stores, retain their level and older compatibility contract.

Actual native snapshot/export/import on 24MiB real CLDR object (compressed bundle 2,004,192 bytes, 108 unique chunks) and 256×64KiB mixed real CLDR and gzip objects (bundle 9,147,538 bytes, 343 unique chunks). Three alternating pairs into new nonexistent destination versus deliberately pre-created empty existing level1 destination, same exact bundle and source frame. Actual import uses native file API under exclusive ownership. Every imported snapshot descriptor matches original bytes and every body via native SnapshotOpenFile read, reopen and deep verification; all 12 pass. No external server or altered flags.

| Family | New dest level | Existing level | New allocated | Existing allocated | New files | Existing files | New/old median import ms |
|---|---:|---:|---:|---:|---:|---:|---:|
| large | 11 | 1 | 2,035,712 | 25,243,648 | 10 | 115 | 43.28 / 42.51 |
| small-mixed | 11 | 1 | 9,175,040 | 18,239,488 | 10 | 605 | 34.44 / 38.55 |

New stores publish actual one pack and ~one compact segment worth of manifest metadata; existing destinations remain loose. New physical file allocation is -91.9% and -49.7% relative to old empty destinations on these fixtures, no explicit conversion needed. These are summed actual file allocations, not full filesystem free space including directory blocks. Existing compatibility and no unilateral format upgrade are genuine behavior, not missing capability. Keep this resolved, do not implement a redundant direct-import switch. Other existing store migrations require explicit existing supported maintenance.

Reproduce on exact owner source + included normal object-ingest helper and test, TestBacklogBundle209NewStore. Real corpus paths in ZEROS3_LZRC131_ROOT. Raw ordinary logs and exit receipt retained.
