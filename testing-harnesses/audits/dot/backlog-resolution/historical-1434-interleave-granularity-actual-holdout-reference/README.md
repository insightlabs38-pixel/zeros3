Two actual corpora (owner source+mixed and independent installed Go executable+mixed, distinct physical record sizes), native raw/compressed pack ×16/64KiB proof slices, k4/m2. Six mapping geometries: native contiguous (run0), 1/2/4/8/16 slices per column before round-robin. Native baseline bytes/sums/parity verified against actual protEncode; every complete pack original byte exact for every two logical column loss and every selected range for all geometries. Both corpora pass.
Median grouped 8 adjacent-record helper ratios vs native for one/two data-column loss; healthy fanout ratio:
run1 source .636/.491,3.514; ELF .602/.449,3.546
run2 source .711/.594,3.333; ELF .648/.503,3.528
run4 source .833/.757,2.528; ELF .743/.615,3.243
run8 source .923/.923,1.757; ELF .859/.801,2.550
run16 source .969/.963,1.312; ELF .907/.903,1.765.
Healthy helper ratios all near1.005 source/.999 ELF regardless run for groups, but request fanout is the real cost. Cold4KiB source under coarser interleave often worse (run4 one1.022/two1.042); ELF run2 one.890/two.958 with healthy fanout1.062. Whole-record run1 source .826/.774, healthy fanout1.869; ELF .760/.676, fanout2.169. Modeled allocation max overhead run1 source1.27%/ELF.26%; run2/4 source2.28%, ELF.85%/2.09%; run8/16 ELF5.47% (tail bloat). No single geometry dominates, strong for bulk degraded read/restore oriented representation; retain native contiguous for healthy random direct access absent measured economics. Model fanout and slice bytes are not remote performance claims; no new format or default. Preserve exact pack body, layout binding and physical failure independence if future native implementation. 


Exact original historical artifact sha256: 0e5e72fcc892ad642d6cccdb579a9e5c3ed8a9c8005c9dd6edc20efce4d4af66. Independent study or checkpoint; not a cumulative patch.
