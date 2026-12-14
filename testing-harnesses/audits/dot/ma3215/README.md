# MA3215: Bounded small-pin proof crossover

Grouped and legacy layouts used the exact published pin, including
repeated component digests. After successful publication, verified
missing components and short physical files by mutating only loose
fixture storage; both paths refused the same first component. An
inconsistent manifest length also produced the exact same error.
These three failure cases passed both ordinary and race.

180 interleaved samples at 1, 3, 8, 16, and 17 pieces checked 21,600
exact point proofs. At 1–16, binary proofs used 26–59% less allocation
across layouts; at 17 the guard fell back with unchanged allocation.
Grouped elapsed medians were 0.65–0.83× stock; legacy 0.77–0.99×,
with the eight-piece legacy control near parity. These are native
proof durations, not signed request latency, and run-to-run spread
matters for small shapes. No 139-piece promotion.

MA3228 independently tests a clean implementation that reuses the
fresh proved root in non-pin walks and avoids a third root read if
shape changes. No default changed here.
