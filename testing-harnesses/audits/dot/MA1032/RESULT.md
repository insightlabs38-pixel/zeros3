# MA1032: rolling hashes, checked layout, empty-anchor matching

Integrated DF65/66 097a411. Independent leaf experiments; no default changes yet.

- Pre-rotate the outgoing buzhash table for the default 16-byte window. Four windows (4, 16, 31, 64), six fixture shapes, recycled table inputs, multiple/empty base slots and matched localities 0/24 preserved all memory-index slots, table stats, generated ops and restored bytes. Independently compared the two-worker windowed table and its base checksum/read counters exactly.
- The windowed build was most promising: repeated medians jq 6.67→4.60 ms (unchanged repeat 6.12), nginx 4.39→3.65 (repeat 4.48), unrelated 5.99→5.09 (repeat 6.11). curl also beat the first control, but the unchanged repeat moved almost as far. Ordinary memory build and matching did not separate consistently from A/A.
- Empty-anchor memory match avoids scanning 100 KiB to rediscover there is no match: ~0.81 ms→26 ns, still one identical literal and 64 B allocated. Real optimizer frequency is unknown and nonempty controls showed no consistent benefit. Confirm full windowed replay before carrying a guard to that path.
- Fusing length layout and reducing one temporary did not reduce observed allocator counts in the tested size classes, including tiny slices. Do not recommend it as a standalone patch.
- Reproducer, exact fixture pins and four-run raw matrix below. Windowed narrow follow-up should use paired interleaved runs and check encoded records, not only tables.
