# MA3684: small-row guard for exact archive point lookup

MA3666 revalidated selective decode on DF106/107: eight
or more persisted versions benefited, one slightly regressed.
Retain the stock full decode for one-to-three persisted
versions using the encoded count, then use the established
checked projection. All parser diagnostics, layers, exact
command output and loaded version objects remain unchanged.
Place count-boundary cases at widths 1,2,3,4,5 plus large
real histories; exercise signed replication, restore,
malformed legacy timestamps, race and both architectures.
This is a clean successor for the current owner, not a stack
on MA3658's prior producer stamp.
