# MA316: Native LZRC does not inherit the GPU far-match threshold win

**Neither threshold selected.** Keep the existing encoding grammar and
repeat path; suppress only ordinary distance edges below a fixed length.
Light excludes lengths below 4 at 2,048+ bytes; aggressive requires 5 at
2,048–8,191 and 8 at more distant positions. Existing parse prices and
fallbacks remain. Both new streams decode byte-exactly in the stock decoder.

| Native encoded block | Stock bytes | Light | Aggressive |
|---|---:|---:|---:|
| Go runtime, unprimed | 21,052 | 21,039 | 21,536 |
| Go runtime, primed | 10,662 | 10,654 | 11,042 |
| Parquet, primed | 41,758 | 41,726 | 41,736 |
| SST, unprimed | 32,869 | 32,887 | 33,409 |
| Mixed, unprimed | 50,434 | 50,474 | 51,176 |
| Engine code, primed | 18,086 | 18,080 | 18,706 |

Nine families × two dictionary regimes × five paired rotations. Light
storage changes are tiny in either direction, with inconsistent encode and
decode time. Aggressive loses 3.56% coded bytes on primed runtime source
and does not buy a stable decode benefit. These are coded-block bytes
without pack/page framing, and times are CPU-local.

Compared with the GPU setting summarized in LR178, existing LZRC prices
already incorporate distance entropy, its matches and contexts differ,
and no GPU warp occupancy is involved. Do not port either threshold.
