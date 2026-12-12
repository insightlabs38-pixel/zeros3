# MA2153: Typed publication closure checking

A pin/delta record already contains typed component digests. On the publication path, avoid encoding those digests as heap strings and decoding them before pin/stat. For the representation form, use the same closure after checking its declared bases, rather than building it a second time. Both changes leave validation order and checks intact.

Seven paired native tests per mode use real nginx source content and a native generated representation. Each case publishes through the normal authority writer and reopens to check exact original object data.

| Isolated arm | Allocated bytes | Median CPU | Median wall |
| --- | ---: | ---: | ---: |
| Typed, 1 pin piece | 0.480× | 0.625× | 0.601× |
| Typed, 64 pin pieces | 0.773× | 0.848× | 0.863× |
| Typed, 4,096 pin pieces | 0.776× | 0.794× | 0.799× |
| Reuse closure, native representation | 0.504× | 0.508× | 0.457× |

Ratios time the closure check, not all publication or maintenance. When combined, the wide CPU sample is noisier (0.972×) while allocation stays 0.776×. The standalone candidate is checked independently against representation/delta lifecycle and publish-refusal guards.
