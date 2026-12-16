# MA4102: determine whether frame sizing helps under memory pressure (MA4102 import-only retry)

Use only MA4068's verified final-envelope plus residual/literal
sizing factor, independently of MA4070 and other patches. Compare
native memory target with Go's soft 96/192 MiB heap targets on
the exact tensor and mixed whole-plan fixtures. Reopen and
collect before measuring, rotate normal arms, preserve decisions
and journal, and log allocation, GC cycles, scoped pause and
elapsed. A runtime soft target is not RSS or a hard memory limit.
Race is correctness only; do not use its timing as a deployment
measurement. Hold if smaller alloc does not buy useful CPU work.
