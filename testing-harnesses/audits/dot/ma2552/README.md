# MA2552: bound storage for strictly single-use proof reads

The exact LR747 schedule motivates a narrow executor optimization.
For a large, strictly ordered one-use plan, keep only one serial
read-result slot or the existing parallel claim-window-sized ring.
A scheduler copies the data/error job before freeing a ready slot
and advancing the claim window. Reused and small schedules keep
the old dense path. No change to hashing, read count, proof identities,
prefetch order or retention policy.

A native disposable fixture uses distinct multi-chunk objects, enough
for repeated ring wraps, and compares exact stock issue details across
serial and parallel proof. Include healthy, logical mismatch and
late removal, plus official equivalence and race checks. The slot
count is a structure bound, not a storage or wall-time claim.

Result: 862 actual distinct reads used one result slot in serial
and six with three workers, with exact healthy, logical-damage
and real late-removal reports. The reused control stayed on the
original dense path; its timing controls overlapped. Four focused
and two race groups passed. This is a buffer metadata bound, not
a reduction in bytes read or stored.
