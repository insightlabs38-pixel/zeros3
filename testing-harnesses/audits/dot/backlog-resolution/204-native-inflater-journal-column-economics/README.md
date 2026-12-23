# 204: native bounded inflater with exact column reconstruction

**Held negative for default sealed-journal format.** Final discrimination for 201/203, using exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Use current native inflateSealBlock with existing raw logical size/CRC for the plain incumbent. The experimental column variant uses the same native bounded inflateInto on precisely sized transformed output; then exact contiguous inverse, identical source CRC32C and full byte comparison. Compare per-block scratch to a caller-owned reused temporary (sequential, not a claim about concurrent native cache). No change to native format or recovery semantics.

Three fresh native 4096-operation workloads; six rotating repetitions each with 12 complete decode passes. 54 actual exact lanes; each source store deep verifies. Median:

| Workload | Current native decode ms | Columns ms | Columns reuse ms | Allocated bytes native / columns / reuse |
|---|---:|---:|---:|---:|
| overwrite | 22.87 | 49.84 | 45.78 | 9.73 / 24.55 / 15.09 MB |
| mixed | 20.38 | 44.58 | 41.87 | 8.67 / 22.12 / 13.76 MB |
| longkeys | 14.37 | 38.10 | 35.47 | 7.90 / 20.87 / 13.27 MB |

The current native bounded inflater is materially faster than stdlib reference (203); even scratch reuse leaves a 2.0–2.47x decode wall penalty and 55–68% more allocation. Some large scheduling outliers in candidate controls preserved; direction remains clear across repeats. Exact logical bytes including all history, order, checksums preserved; the 9.6–19.9% archived storage opportunity from 201 may be useful for infrequently replayed backup representations, but not for ordinary sealed history by default. A new format, lifecycle, and random read pricing would need a much stronger decode path. Preserve results and reference implementations, do not remove history to buy space.

Reproduce on exact owner engine with included test files, run ordinary TestBacklogSeal204NativeInflate. No full-suite or native format qualification claim.
