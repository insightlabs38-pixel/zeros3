# MA4078: reserve exactly the verified CLR layout entries

Roslyn rebuild of the same 2,472 managed components, exact canonical
components, output bytes and charged work; owner managed lifecycle, ordinary and race.
Five ordinary rotated rounds on the pinned assembly.

| Arm | Median allocated bytes | Median elapsed | Paired elapsed wins |
|---|---:|---:|---:|
| Stock | 266,131,592 | 0.968 s | — |
| Exact layout capacity | 251,455,616 | 0.948 s | 3/5 |
| Bounded body-geometry reserve | 252,258,312 | 1.317 s | 1/5 |
| Both | 237,582,368 | 1.113 s | 2/5 |

MA4108 qualifies only exact layout capacity (14.68 MB less).
Do not promote body reserve from allocation savings alone with this
timing result, and do not compose with independent row ownership or
token masks. Profile another real method-body ownership distribution
before deciding whether any body-growth mechanism has a faster shape.
