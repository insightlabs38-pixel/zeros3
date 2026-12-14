# MA2917 · Allocations fall on true store reopen with bounded seal scratch

Paired full read-only open plus grouped refresh versus the already
qualified MA2909 bundle, on two real 24,000-pin ext4 stores. At the
default 1 MiB target, total allocated bytes fell 5.7% (7/7); CPU
8.5% (5/7) and wall 5.6% (6/7) in paired medians. The smaller
64 KiB sensitivity store had more real sealed groups and reduced
allocated bytes 13.6% (7/7), with CPU/wall wins in 5/7.

The two grouped trees, every deciding location/older history, and
672 signed ranges matched exactly. The larger MA2913 repeated-group
kernel percentages are not full-store results. Warm allocation is
the robust claim; no media latency or smaller group-size default.
[MA2921](../ma2921/PLAN.md) qualifies the combined implementation
with one parser and no lab switch.
