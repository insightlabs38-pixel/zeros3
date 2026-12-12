# MA2116: try to reproduce the big-block timing penalty

Hold out nginx release bytes instead of zstd and increase each arm
from three to 20 checks. Keep the production 16 MiB block size and
use a 59,097-byte tail. Compare stock, MA2113's right-sized work, and
the same scratch optimization with the stock channel capacity.
All modes reproduce all digests and exactly the same ReadAt calls
and byte lengths. Nine rotated pairs per lane.

| Unverified content | Mode | Paired CPU ratio | Wins |
|---|---|---:|---:|
| One full block and tail | Full patch | .986 | 5/9 |
| One full block and tail | Preserve stock channel capacity | 1.025 | 3/9 |
| Short tail only | Full patch | .173 | 9/9 |
| Short tail only | Preserve stock channel capacity | .159 | 9/9 |

The earlier +8.5% intermediate-lane CPU result did not reproduce.
Restoring the old queue capacity does not produce a consistent gain
on the intermediate lane. Short-tail allocation fell from roughly
1,049,378 to 66,322 bytes per check with the full patch. Retain MA2113
as a verified-prefix/short-tail allocation improvement, not a claim
of universal timing gains.
