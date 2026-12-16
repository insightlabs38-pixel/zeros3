# MA4212: exact raw base spans behind model-range reads

The uniform top-container estimate was already rejected in MA4196. Test
the separate first-base, same-target-offset approximation against every
actual raw tensor input requested by the native decoder. Work from a
validated ZN7 directory and the immutable original Safetensors base layout:
take complete windows, the actual reference slot and tensor index,
and convert to base dtype width. Compare the entire observed digest,
offset, length multiset (not just totals), without imposing load order
on parallel workers. Count consecutive whole-read calls as they really
happen rather than fitting an ideal sorted union. Direct raw and CDC
controls must show no ZN7 input. Verify 64K and 16K windows plus signed
latest and verified exact archived bytes in both native lanes.

Raw typed arrivals only. Gap handling, permutation, quantization, recursive
ZN7 and CAS amplification are explicitly outside the quoted model.
Record per-scope discrepancy and test both support and cost independently
before attempting to change the solver.
