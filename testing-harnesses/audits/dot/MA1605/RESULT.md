# MA1605: combined private multipart completion workspace

Base `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Use this patch](multipart-completion-workspace-df7374.patch)
instead of stacking with [MA1602](../MA1602/RESULT.md). It includes
fixed-size ETag decoding, post-proof reference reservation, and
reusable source buffers scoped to one ordinary multipart reader.
Unrelated CAS readers still own their buffers. Pack/loose choice,
payload and block validation, proof checks, CDC, wire responses,
and storage formats do not change. The multipart reader copies
the verified bytes before reusing its scratch for the next read.

[MA1603](../MA1603/RESULT.md) and [MA1604](../MA1604/RESULT.md):
90–95% less cumulative allocation across loose, warm DEFLATE,
raw-packed and mixed 12 MiB fixtures with identical source
reads. Packed CPU improved across MA1603, but does not generalize
to every MA1604 lane. These are not live-heap or WAN claims.

Qualification: four normal and three race tests, two Linux builds,
exact zero-fuzz application, verified producer source seal and
unchanged producer checksums. Additional same-source
[MA1606 checks](../MA1606/RESULT.md) cover loose, warm DEFLATE and
actual offloaded cold chunks. No new default or proven route.
