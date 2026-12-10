# MA1039: frame output, matcher scratch and raw literal reserve

Hold the stack. Integrated DF65/66 097a411. Independent segment container sizing, worker-owned matcher-op scratch, large solitary-literal reservation, stack and A/A. All 216 record comparisons across three encodings and three input shapes met byte and exact stats checks.

- Reused op slices saved ~7–10% aggregate allocation in the unsegmented real Git/libarchive controls; allocation events fell from about 1,500 to 1,150–1,170. Not a stable speedup. Scratch's ZW3 reduction was small and a libarchive ZW3 repeat was slower.
- Exact segment sizing cut some coded allocation events but had little effect on whole allocated bytes. Reserving solitary raw programs did not clear the native window gate.
- The combined stack was ~25% slower on the Git ZW3 median while A/A was nearly flat. No default change, no claim about served latency. Preserve the variants separately for a caller with measured op-slice pressure.
