# 203: contiguous decoding for reversible frame columns

**Held follow-through, no native format adoption.** DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Improve the exact 201 reference decoder without changing a single encoded byte. It reconstructs headers, CRC and payload into one contiguous output instead of allocating per-row headers/payloads and appending them again. Same source journal data and level-6 coding.

Three actual 4096-operation journal fixtures; six rotating repetitions per variant, 12 exact whole-block passes each. Every plain and reference block decoded with complete byte equality and store deep proof. The prior reference codec and this inverse are independently reproduced from supplied source. Observed median for each 12-pass lane:

| Workload | Plain ms | Original columns ms | Contiguous columns ms | Allocations bytes plain/original/contiguous |
|---|---:|---:|---:|---:|
| overwrite | 55.87 | 85.47 | 68.78 | 25.26/84.29/39.98 MB |
| mixed | 53.80 | 89.38 | 67.81 | 21.97/75.33/35.53 MB |
| longkeys | 38.41 | 79.04 | 57.38 | 20.21/68.36/33.20 MB |

Allocation counts original ~101–102k→2.2–3.0k, bytes -51–53%, wall -20–27% relative to reference 201 decoder. One 503ms contiguous overwrite scheduling outlier recorded, medians reported. But still ~23–49% wall and ~60–65% bytes over simple plain compression in this reference, despite the 9.6–19.9% encoded-byte savings. Native sealed journal uses its own bounded inflater and CRC, so this stdlib-based reference is not a native decode benchmark. Next discriminate with actual native bounded inflater, exact reconstructed CRC and reusable scratch; avoid new format until compatibility and native replay evidence support it.

Reproduce with exact owner engine and included tests 199, 201, 203; run TestBacklogSeal203Decode. All reference and native source fixture proofs pass, not a native format or full replay qualification.
