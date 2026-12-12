# MA2160: Integrated DF81 reader and grouped-authority I/O portfolio

Use this as one patch from pristine DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, not as another layer over MA2145 or one of the component patches. The engine is `35aa81b3156f777d4d929b35fd3ea93998caff60` before and `6690e1207cd94671e219d81af84336efe8e7dd3f` after. The patch updates one test fixture to match the existing reader portfolio.

This adds five independently validated changes to MA2145: winning-tomb membership only (MA2148), bounded sealed reload scratch (MA2155), density-aware compaction backing (MA2157), typed publication closure checking (MA2158), and single-buffer grouped seal output (MA2159). No format or product default changes. Timings in component reports apply to their individual workload; this portfolio is a correctness qualification, not an aggregate speedup.

Keep the independently qualified wide writer framing MA2162 separate. The idle-group trigger, CRC arithmetic, layout dictionary, and partial materialization experiments are not in the bundle.

The combination passes 31 focus and 28 targeted race tests, 144 pinned proof/layout comparisons, 54 exact signed responses, both Linux builds, and independent exact application. Focus includes DF42; its long race case already passed in MA2145 before these grouped-authority-only additions. This is a targeted qualification, not a full-root suite.
