# LR790: test variable-size verification schedules on real CDC histories

[LR789](../lr789/README.md) found policy room in synthetic traces. Here
the actual ZeroS3 writer ingests adjacent curl and CMake releases, both
stored gzip bytes and their original tar streams. Test stock next-use,
read-count scoring, and stored-byte scoring at 256 KiB, 1 MiB, and 4 MiB.

| Real release pair | References / distinct | Stock reads at 1 MiB |
|---|---:|---:|
| curl tar streams | 424 / 414 | 414 |
| curl gzip archives | 145 / 145 | 145 |
| CMake tar streams | 1,316 / 1,249 | 1,249 |
| CMake gzip archives | 380 / 380 | 380 |

All three policies tied for reads, logical bytes, indexed stored bytes,
and peak retained bytes in all 12 case/budget combinations. Whole
verification at 1 MiB recomputed the original object digests. Focus
covered both families; the curl pair also passed under race.

No policy change. The largest stock peak was only 239,390 bytes, so
these histories do not put pressure on a 256 KiB budget, let alone the
engine's normal 64 MiB. A useful follow-up must keep enough shared
bytes live across a larger logical reorder, rather than tune on these
ties. Indexed stored bytes are not physical I/O or remote traffic.
