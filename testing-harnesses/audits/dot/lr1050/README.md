# LR1050: freelist role is not a sufficient archive grouping rule

SQLite 3.55.0, 4/16 KiB main databases, two payload distributions
and secure-delete ON/OFF. Insert, delete, refill, deeper delete
and VACUUM. All 160 reconstructed databases are byte-identical
and pass SQLite integrity and query digests. Entire raw database
address space is preserved, including unused-page bytes.

Grouped free leaves within the original 32 KiB windows raise
retained encoded bytes in all eight histories (+0.1% to +18%).
Separate individual free leaves increase retention +0.2% to +76.6%.
Their useful input in the sampled live-page panel after delete
fell only 0–12.4% compared with contiguous windows. Independent
pages are a distinct control: for random 4 KiB pages they save
19–20% retained and about 87% cold input; for 4 KiB text they
cost 81–96% more retained despite reducing that input.

No role-based default. This compares immutable synthetic database
snapshots and charged index geometry, not physical ext4 or real
SQL query traces, and applies no change to SQLite or ZeroS3.
