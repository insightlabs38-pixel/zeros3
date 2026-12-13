# MA2787: the existing body cache already absorbs most tiny-piece routing

Native MA2784 archive fixture with exact signed whole/range responses.
Six consecutive phases of 96 requests per process; fresh process for
each cache budget, authority-record cache disabled, windows off, stock
locator with visit instrumentation enabled. Every one of the 1,728
responses was byte-exact. Pack/locator inputs unchanged.

| Body cache | First-phase level visits | Sixth-phase visits | All six phases |
|---|---:|---:|---:|
| Off | 27,145 | 27,105 | 162,670 |
| 2 MiB | 16,955 | 2,695 | 37,230 |
| 32 MiB (default) | 15,060 | 955 | 24,070 |

Default removed 85% of routing visits over all phases and 96% in phase six.
It still saw 4,777 body misses, versus 4,000 in the simplified LR817 model.
The model captures direction, not warm-up or admission exactly.
Counters deliberately enabled; no timing inference. No reason to add
another cache for this tiny-piece fixture. Test wide authenticated ranges
on independent release inputs before ruling on larger pieces.
