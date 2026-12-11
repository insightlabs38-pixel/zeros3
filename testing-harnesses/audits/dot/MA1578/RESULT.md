# MA1578: bridge one intact persistent-cache page per origin run

The MA1576 sparse/wide/whole sequence, persistent cache cleared
before each sequence, incumbent vs a test-only range planner.
When at least eight pages were owned initially, the variant may
connect adjacent missing-page runs across one known intact
persistent-cache page. Discard that extra response page rather
than overwriting the local page, and keep the existing max GET
size and normal page/record verification. S3 GetObject does not
support multiple ranges in a single GET, so the extra bytes are
an explicit tradeoff. Three interleaved pairs, 1,200 exact signed
responses.

| Frame size | Whole GETs | Whole returned bytes | Paired response CPU ratios |
|---|---:|---:|---|
| 64 KiB | 34 -> 31 | 2,555,904 -> 2,605,056 | 1.03 / .97 / .95 |
| 16 KiB | 36 -> 34 | 2,801,664 -> 2,834,432 | .87 / .90 / .30 |

Sparse/wide request counts and bytes did not change in any pair.
The .30 ratio is an isolated baseline outlier; don't count it
as a repeatable win. The request saving is repeatable and costs
exactly 16 KiB per avoided GET here. No change to default until
there is a demonstrated latency or cost win beyond loopback.
See [S3 GetObject](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html).
