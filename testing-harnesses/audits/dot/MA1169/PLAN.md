# MA1169: reuse index scratch only if a dense native path benefits

MA1167 cut index-only allocations by 87–97%, but reduced ordinary native
screen allocations 0.7% and did not improve CPU consistently. Use native
small-object packs with a much higher footer density. Keep a tiny-object
and a normal byte-length lane, current CRC/exact index validations, exact
policy and probe byte counts, full-store Verify and sampled signed reads.
A replay of the writer-only DF62 fixture is not an adequate promotion gate.
