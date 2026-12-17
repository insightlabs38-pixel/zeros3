# LR1128: bundle member proof cost depends on roster density

After a full object digest match, the current bundle trailer checks
each retained member by scanning for its exact (ID, offset, size)
tuple. Under a modeled offset-sorted trailer, first proving strict
offset order and then binary-searching with a full tuple check can
pay at wide rosters, but introduces overhead for one or a few
queries. A nonmonotone or ambiguous trailer needs the same exact
membership fallback as today. Do not sort the authoritative source
or relax per-object full hashing.

The executable model counts exact lookup comparisons for 8–2,048
members and different retained fractions. It is not a timing result:
for example, at 2,048 queried members the linear reference checks
over two million rows, while the ordered model makes tens of
thousands of comparisons. A native trial should use actual bundle
member counts and sparse retained roots. Keep the MA4610 proof
buffer and MA4612 trailer representation experiments separate.
