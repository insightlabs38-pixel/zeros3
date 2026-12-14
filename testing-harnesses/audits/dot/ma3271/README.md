# MA3271: Combined DF97/98 hedge and multipart patch

Apply the [forward patch](sealed-df9798-hedge-and-multipart.patch)
to exact DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine blob `aa73397937384e88f2646b2417ef8ce3327ffb0d`. Result
`f998da488eef8e96bed3c112c2718cf4e360985c`. The [inverse](reverse-df9798-hedge-and-multipart.patch)
restores the exact original bytes. Use this instead of stacking
[MA3266](../ma3266/README.md) and [MA3268](../ma3268/README.md), each of
which is still separately usable when only one change is wanted.

The composition shares an alternate request among readers waiting on
the same exact pending remote byte range, without populating the cache
from the alternate or changing its retry policy. It compacts the
ordered multipart reachability run without changing which live roots,
session visibility, expiry or bytes are observed.

The combined engine passed 17 top-level tests both normally and
under the race detector (including all 12 DF97/98 tests, exact
same-range and disjoint hedge controls, both root and actual
expiry checks and the producer test). Both Linux amd64/arm64 builds
and exact forward/reverse reapply passed. The composition introduces
no format change, and claims no extra performance gain beyond the
separate experiments. The retry-limit and body-proof sharing trials
are not included.
