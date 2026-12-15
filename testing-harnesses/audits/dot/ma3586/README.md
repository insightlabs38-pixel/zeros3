# MA3586: real release composition, conditional rather than additive
Exact SHA-pinned curl/CMake releases split into valid signed
parts; 194/373 raw packed input refs. Five arms, including
two stocks; 3 normal rounds and 1 race round per shape.
60 ordinary and 20 race signed final bodies exact, with
verified complete ETags and ready prefix coverage.

| Layout / allocation MB median | Stock A | Prefix only | Raw only | Both | Stock B |
|---|---:|---:|---:|---:|---:|
| curl, settled prefix | 22.86 | 11.39 | 22.81 | 10.33 | 22.83 |
| CMake, settled prefix | 38.50 | 12.97 | 38.56 | 12.39 | 38.52 |
| curl, disabled prefix control | 21.17 | 21.93 | 10.42 | 11.20 | 21.89 |
| CMake, disabled prefix control | 38.27 | 38.43 | 14.48 | 15.30 | 38.40 |

Both arms allocate less than both stocks in every row/pair.
Settled-prefix savings come mainly from the worker, no-prefix
savings from raw assembly. These do not add. No general
elapsed win. Disabled prefix is an attribution control,
not a proposed configuration. MA3598 seals clean composition.
