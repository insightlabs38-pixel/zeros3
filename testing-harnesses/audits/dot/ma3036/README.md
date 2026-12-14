# MA3036 · Typed verifier win did not carry to packed repeat import

All 120 native repeat-import reports matched, with valid base
and target snapshots and actual restore oracles. Typed-only
verification of mostly unique records raised paired import
CPU to 1.228× full and 1.206× delta, versus A/A 0.978/0.991×.
The combined scratch/typed branch reduced unique full allocation
~6.7% versus stock, but did not reach the preregistered scratch
threshold beyond typed-only. Unique delta allocation was high
in several arms, including scratch only, and noisy overall.

Keep MA3033, the qualified bounded reader and lazy diagnostics.
Do not promote typed incoming rows or raw scratch. The tested
arming compared incoming rows, not the separate MA3035
shared-base reader; that needs its own repeat-import holdout.
