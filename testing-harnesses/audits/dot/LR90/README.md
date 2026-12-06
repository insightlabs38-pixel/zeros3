# LR90: keep verified directory bytes instead of duplicating their rows

Stock parses the sidecar into a 40-byte Go row per entry while retaining
the encoded bytes. Over the existing authenticated directory, a uint32
checkpoint every eight rows avoids that second array. Wire bytes, cache
charge, exact SHA check, validation, version and bounded data aliases stay
the same. A buffer beyond uint32 capacity keeps the original row layout.

| Mixed wire rows | Extra resident metadata, original → stride 8 | Parse, original → stride 8 |
|---:|---:|---:|
| 512 | 21,788 → 348 B | 13.0 → 2.15 µs |
| 8,192 | 327,706 → 4,186 B | 226.2 → 28.6 µs |

Those are isolated parse and GC-live results over the same shared encoded
buffers. Including the 3,080,486 bytes of encoded wire at 8,192 rows changes
the modeled index cost by 9.5%, not 98.7%. This is not a store RSS or disk win.

The equal-search-loop ablation matters: the small original row layout
was about 2× faster than compact at 16 rows; at 8,192 uniform, compact
and equal-loop rows tied (84 vs 81 ns), and 65,536 rows favored compact
for uniform and miss but not Zipf. A faster loop explains most of the
apparent warm improvement against stock. Parse and retained-space gains
are independent of that lookup change.

Three genuinely offloaded generated packs: 155 verified sidecar entries
(47 raw and 108 restartable DEFLATE), 37,704 unchanged encoded index bytes,
and 310 exact authenticated returned spans. Also qualified the pre-existing
LZRC and dictionary-backed loopback range path. Retain stride 8 as the
balanced research candidate (no production merge or policy change) and
the same-loop original rows as a simpler small-index control.
