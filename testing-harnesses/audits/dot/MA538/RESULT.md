# MA538: front-coded point lookup gain survives a real reopened namespace

Same exact MA534 candidate against selected-at-design MA519. Created 4,885 objects under real curl/nginx/Lua release filenames, through ordinary puts and immutable V4 checkpoints; reopened and verified all native pages and exact ordered LIST. Matching processes exercised **884,736 exact timed points**, checked real errors for absent objects and exact size/ETag for hits. All hot namespace timings explicitly had no new page reads. In these same six processes 432 signed loopback HEAD calls and 18 signed LIST calls matched, including endpoint behavior. Signed requests are correctness only, not timed improvement claims.

| Warm application lookup, hit | Direct ns/op old → candidate | Candidate relative to mirrored alias, two pairs |
| --- | ---: | ---: |
| curl (4,310 keys, 21 pages) | 883.5 → 698.5 | 0.574× / 0.646× |
| nginx holdout (500 keys, 3 pages) | 787 → 563.5 | 0.827× / 0.607× |
| Lua (75 keys, 1 page) | 544 → 378 | 0.728× / 0.716× |

Misses improve in both alias-relative pairs across the three cases, not always by the same factor. nginx and Lua mixed are both strong. **curl mixed** is unsettled (0.728× / 1.742× versus aliases, aggregate 904→976.5 ns). Retain rather than remove the high run. Good hit/other mixed results meet the direction gate; the run on current MA524 and longer controlled timed cells in [MA541](../MA541/PLAN.md) will determine selection. Do not generalize these proportions to total HEAD/GET or media-cold requests.
