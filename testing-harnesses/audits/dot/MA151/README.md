# MA151: reuse private verification scratch across serial recalls

Recall still streams the remote pack into a fresh local file, syncs/closes
it, then verifies its full structure, records and body SHA before replacing
the stub. The selected workspace reuses a buffered sequential file reader
and decoded scratch across that command's packs. The decoder, digest checks,
pack-specific dictionary state, and other verifier callers remain unchanged.

| Real loopback recall | Existing allocated bytes | Selected | Paired time ratio |
|---|---:|---:|---:|
| 24 smaller packs, 48 records | 20.01 MB | 9.68 MB | 0.909× |
| Four larger packs, 48 records | 12.33 MB | 8.50 MB | 1.027× |

All variants fetched exactly the same bytes (144 and 142 GETs, respectively)
and restored each pack byte-for-byte. Isolated, 20 blocked files fell from
13.33 MB to 2.72 MB allocated. The reader retains the largest buffer used in
one command (up to the existing 1 MiB). These figures are cumulative
allocation, not peak RSS, disk reduction or WAN throughput.

A combined block-local proof and copy buffer saved another 0.82/0.47 MB
over selected in the two full-recall lanes, but had no consistent extra
wall-time advantage. Copy reuse alone was small. In isolation the block-local
proof reduced decoded scratch capacity from 256 KiB to 64 KiB for valid long
DEFLATE without callbacks; archive it as an independent tested alternative.
