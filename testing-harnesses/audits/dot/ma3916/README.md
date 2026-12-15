# MA3916: public signed holdout checks dense coalescing optimism
Exact signed cold whole and small clips on a pinned public CAR family
in three layouts, independently packed with native ZeroS3. Native
pack records and file read bytes agree; the small clip is unchanged
in physical work. This controls format, not three independent
payload distributions.

On whole signed output the physical-order arm reduced 1,047
ReadAt calls to 1,018–1,019, with identical 1,049 verified records
and 454,914 physical bytes. In seven paired local whole runs:
v1 median 2.72→3.40 ms (2 wins); indexed wrapped v2 2.60→2.85 ms
(1 win); indexless v2 3.27→3.20 ms (3 wins). This is far less
actionable than the generated 66→39–40 read-call result in
MA3904. Counts are not remote GETs; do not turn on this selector
in general. A future opt-in test would need a cheap geometry gate
and pack families where enough known records really are adjacent.
