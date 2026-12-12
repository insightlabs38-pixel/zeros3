# LR678: coalesce sealed journal blocks without recompression

Copy the already verified compressed blocks into one ordinary
segment on an offline scratch clone, with adjusted index addresses
and regenerated checksums. Keep the exact logical bytes, prior
checkpoint fingerprints, sequence/CRC boundary and all block sizes.
No change to the wire or disk format. A stock reopen and deep verify,
full journal comparison, signed survivor GET, and older J1 cursor
validation all pass. No production consolidation policy was changed.

| Seal cadence | Segments | Real allocated history + descriptor |
|---|---:|---:|
| 32 deliberately small explicit seals | 32→1 | 135,168→65,536 B |
| Four seals at the normal 1 MiB floor | 4→1 | 2,560,000→2,560,000 B |

The small-panel savings are allocation granularity and file/index
overhead, not compression. The normal-floor panel saved 504
serialized bytes but zero allocated space. Losing fine segment
start boundaries lengthened older-cursor replay: small-panel wall
time was 1.31–1.41× by anchor and normal-floor it was 1.73–1.87×.
Do not merge normal-floor journals for space. LR679 tests keeping
more boundaries for explicitly tiny seal cohorts.

[LogDrive, OSDI 2026](https://www.usenix.org/system/files/osdi26-vickers.pdf)
illustrates that retaining a proven boundary can bound rereads;
its distributed log semantics are not implemented here. Preserving
the byte stream does not preserve ZeroS3's prior cursor scan cost.
