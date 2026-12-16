# MA4296: clean numeric output-scratch and immutable predictor reuse

MA4286 isolated two avoidable full-window allocations in exact-width
predicted NRC windows. Qualify a clean one-stamp composed alternative
using caller scratch for reconstructed words and only a read-only,
identical-dtype, exact-length slice for an identity predictor. Preserve
other modes, narrowing, structured predictors, output digest checks and
physical sources. Pythia's frozen narrowed path remains a true negative
control; OLMo exercises equal-width prediction.

Exercise real and synthetic bit-exact core, unreachable/invalid lengths,
structured affine and narrow controls, exact ordinary and race signed
fixture, both Linux targets and byte-exact forward/inverse. Do not
promote a workload-wide CPU or storage claim from allocation alone.
No change to release policy or storage format.
