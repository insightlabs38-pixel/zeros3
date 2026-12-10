# MA968: verify the ZIP cap inside a known restartable pack record

Real Git/libarchive source TAR prefixes were staged loose so the requested compaction policy actually determines the codec. The ordinary layout contains 180 DEFLATE records; the alternate contains 180 restartable records. Both signed 4 KiB lanes start at the same verified canonical byte offset, 2,275,903, inside a body record with the intended codec. The cap is the only variant per layout.

| Pack block log | Local pack bytes per request (median) | Local file reads |
|---|---:|---:|
| 0 | 1,860,780 → 47,797 | 75 → 1 |
| 12 | 2,202,627 → 61,022 | 75 → 1 |

All 480 timed signed 206 responses and four native whole replays matched exactly. The actual pack return dropped ~97% on both codec layouts. This does not imply the request used the codec's in-record partial decoder: it directly counts delivered filesystem bytes, and the single returned read may still be a whole record. No physical device, remote I/O or default pack-codec recommendation.
