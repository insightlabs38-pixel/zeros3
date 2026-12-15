# MA4018 allocation line attribution

Two sample runs of the same synthetic BF16 planner, separate
setup profiles subtracted. Ranges below are sampled flat bytes,
not additive to inclusive function totals or promises of savings.

| Site | Sampled bytes across two runs |
|---|---:|
| Frame literal program append | 64–74 MB |
| Frame operation slice growth | 64–66 MB total across literal and copy pushes |
| Final assembled envelope append | 31–32 MB |
| Residual operation initial capacity | ~20 MB |
| Residual byte-lane append | 53–76 MB |
| Duplicate residual envelope lane copy and growing output | 31–39 MB |

MA4054 sizes the envelope, writes residual/literal lanes
directly to their final owned buffer, and separately delays
building residual operations that would have no conversions.
Frame construction itself remains a separate lead if these
changes leave the literal-program and op-slice costs dominant.
