# MA2870 — Avoid growing covered descriptors and copying uncovered packs

At 4,096 real V2 packs, reserving the exact count of validated dense
descriptors cut full reopen allocations 11.2% beyond the sealed fence,
with CPU at parity. The separate combined destination cut allocations
2.6% at half coverage and 4.8% at sparse coverage, without reliable CPU
gain. The no-run control was unchanged in allocation and exact output.

All 672 signed ranges, deep verification, and native pack bytes
matched. A high-failure control with 1,024 absent files preserved
failed-path order and kept the resulting slice's spare capacity
bounded. Keep attribution and price exact dense reservation at the
default million-row workload before separate clean qualification.
