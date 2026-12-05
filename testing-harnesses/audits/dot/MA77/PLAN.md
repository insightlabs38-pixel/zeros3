# MA77: structured numeric fit and native model codec hot loops

Cover DF39 contiguous lines 109394–111105: affine least squares and score
scans, exact low-rank materialization, small matrix factorization, float
numeric framing, residual mapping, derived window helpers, and rANS
encode/primitive paths. Read additional callers only as dependencies.

1. Measure repeated full model delta construction across ranks and reuse of
   scratch matrices without changing seed, operation order, factors or
   encoded bytes. Profile exact scalar permutations before adopting them.
2. Compare one fused affine candidate sweep vs four native score passes,
   including half/BF16/F32, structured cases, nonfinite and signed-zero
   escapes, ties and row/block/tensor geometry.
3. Examine FPE/NRC encode hot spots (not LR46's decoder table work). Choose
   bounded cases where exact paired byte streams can show value. Include
   previously unused raw/no-prediction path on authentic model slices.
4. If plausible, test sparse exact structured probes separately. Never
   trade authenticated read geometry, full replay or exact corpus output
   for a speculative small compression win.
