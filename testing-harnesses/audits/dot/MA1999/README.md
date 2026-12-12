# MA1999: duplicate verified index fills under a cold burst

Twenty-four concurrent readers start together, sharing three
real, ordinary offloaded read indexes. Checked every returned
offset, kind and encoded entry against the verified parsed data.
Compared the stock fill with a per-key in-flight load prototype,
in eight alternating pairs.

| Stub-read setup | Stock file opens | Coalesced file opens |
| --- | ---: | ---: |
| No artificial delay | 3–6 | 3 |
| 200 µs added per local open | 24 | 3 |

No-delay medians were 52 vs 41 µs wall per whole burst. With
injected overlap, 1.256 vs 1.214 ms. This tests deduplicated local
open and parse work, not body GETs or a real slow filesystem.
The current valid fixture is often already near one fill/key.
No production single-flight cache change selected here.

Reproduce by running generate.py on the pinned DF79 zeros3.go,
adding this test, then running the TestMA1999ColdVerifiedReadIndexBurst
Go target once on Linux. No endpoint beyond the signed loopback.
