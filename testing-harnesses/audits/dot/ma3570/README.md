# MA3570: adopted digest text reuse is not the crossover
Verified loose/raw-pack assembly with actual 11 MiB parts,
irregular part boundaries, exact canonical manifest, explicit
legacy uppercase normalization and exact completed bytes.
Normal and race passed these and the direct-pack canonical
control. The 9 GiB FB02 stress case was explicitly skipped
by the short lane; this test adds no signed timing claim.

Five two-stock pairs per layout. 11 MiB loose allocated
12.71 MB versus 12.19 MB repeat stock and 12.16 MB candidate.
Raw-packed 12.73 MB versus 12.21 MB repeat stock and 12.71 MB
candidate. Elapsed mixed. Do not promote or claim a material
end-to-end gain. MA3572 tests the larger packed payload buffer
cost independently, without digest text reuse.
