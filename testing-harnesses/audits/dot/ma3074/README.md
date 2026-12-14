# MA3074 · Direct allocation-free byte ordering

All 132,617 exact comparator pairs matched. Direct language comparisons
(`string(a)<b`, then `string(a)>b`) allocated nothing on Go 1.27.0,
unlike the generic library calls measured in MA3071. Median kernel CPU:
ordinary common-prefix 19.0→7.5 ns, long common-prefix 193.8→26.6 ns,
mostly equal 22.4→7.3 ns. Early mismatches slowed 4.8→6.7 ns and tiny
keys were 6.0→6.4 ns. The fixed word and length-gated word were slower
than direct ordering on affected shared-prefix shapes.

No unsafe conversion and no product change. MA3076 tests exact API
and directory behavior, with early-exit and unchanged A/A controls,
before considering a clean patch.
