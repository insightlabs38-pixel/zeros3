# MA3554: same physical oldest cohort, fewer durable barriers
Actual automatic maintenance on exact DF104/105, local ext4
and unmodified fast syncs. SHA-pinned release bytes with
constructed duplicate-burst timestamps, not production traces.
Both age variants freed the identical allocated blocks per
pair and always selected the same oldest cohort. All five
arms expired 128 uploads and kept protected part bytes
across reopen. No pack-space or production latency claim.

| Fixture / median allocated bytes freed | Stock A | Stock B | Age only | Group only | Both |
|---|---:|---:|---:|---:|---:|
| curl | 1,302,528 | 1,200,128 | 2,785,280 | 1,241,088 | 2,785,280 |
| CMake | 339,968 | 348,160 | 909,312 | 245,760 | 909,312 |

Five complete sets per corpus ordinary and one under race.
128 / 128 / 128 / 8 / 8 barriers respectively in table order.
Combined beats both stocks on elapsed 2/5 curl and 3/5
CMake: no general speed win. Median selection lock 67 us curl
and 32 us CMake versus 23–29 and 17–18 us stock. Group-only
did not deliberately choose the same uploads as the stocks.
Independent from MA3533 actual process cuts (not power loss).
Separate MA3562 reproduces the clean patch mechanics.
