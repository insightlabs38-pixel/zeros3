# MA2769: combined seal reload repeat with stock placebo

Same MA2764 executable, three arms, 12 order-rotated rounds per
shape. Placebo runs the stock decoder in the identical binary.
All 108 replays matched exact record, tomb and group-file digests.

| Target | Combined allocation | Combined CPU / elapsed | Placebo CPU / elapsed |
|---|---:|---:|---:|
| 8 KiB | 0.795× | 0.856× / 0.868× | 0.986× / 0.883× |
| 256 KiB | 0.731× | 0.867× / 0.883× | 0.979× / 1.014× |
| 1 MiB | 0.722× | 0.836× / 0.847× | 0.997× / 0.995× |

The allocation reduction held all 12 times per shape. At
1 MiB the combined mode used less CPU in 10/12 and finished
earlier in 9/12; the placebo was near stock. Tiny elapsed gains
are indistinguishable from the placebo. Nothing failed the
preregistered loss gate. Qualify the combination restricted to
one grouped reload; leave the earlier six-patch overlay as-is.
