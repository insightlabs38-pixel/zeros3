Median of 3 reps per run, both runs shown (run0 / run1). strict counts include the .zeros3/catalog.json file.

| tree | files | native strict ms | native catalog ms | get+write ms | tar -x ms | bundle MiB | range p50/p99 us snapfile vs direct | image-object shared KiB | volume shared KiB |
|---|---|---|---|---|---|---|---|---|---|
| src | 977 | 393 / 444 | 367 / 388 | 382 / 390 | 76 / 52 | 3 | 2,128 vs 207,824 / 2,124 vs 195,639 | 1592 / 1592 | 28 / 24 |
| cpy-3.13.1 | 2294 | 1618 / 1197 | 1255 / 1153 | 912 / 1006 | 106 / 129 | 12 | 2,141 vs 102,487 / 2,109 vs 100,445 | 6140 / 6140 | 32 / 32 |
| golang-1.24-src | 14123 | 5066 / 5011 | 5054 / 5250 | 5258 / 5149 | 409 / 427 | 39 | 2,234 vs 245,663 / 2,234 vs 241,778 | 26632 / 26632 | 36 / 28 |

src: strict refused: snapshot export: keys that cannot be files under this profile: 24 keys (first: "include/uapi/linux/netfilter/xt_CONNMARK.h": case-folding collision); catalog result {'conflicts': 24, 'opaque': 24}
