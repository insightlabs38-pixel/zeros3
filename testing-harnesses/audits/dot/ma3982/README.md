# MA3982: namespace suffix sorting leaves decode cost

3,072 real writes through the two journal generations, including
repeats and an irrelevant sibling prefix. Exact sorted unique keys
and empty nil result matched, ordinary/race plus signed projection
controls. Compare one prefix calculation, length-exact key slice,
and both. Time warm on-disk journal replay; not whole-client latency.

| Journal / selected keys | Stock allocation | Exact key slice |
|---|---:|---:|
| J1 / 2,645 | 1,657,400 B | 1,548,416 B |
| J1 / 1,621 | 1,490,840 B | 1,417,312 B |
| J2 / 2,645 | 2,217,016 B | 2,108,032 B |
| J2 / 1,621 | 2,050,456 B | 1,976,928 B |

Prefix hoist alone was allocation-flat. Elapsed varied, and
empty scopes still spent about 1.28/1.84 MB despite returning no
keys: complete journal decoding dominates. Keep exact reservation
as separate modest evidence, not a general speed patch. MA3994
tests already validated typed digest reuse on overwrite/delete
histories against the new DF110/111 owner; no skipping validation.
