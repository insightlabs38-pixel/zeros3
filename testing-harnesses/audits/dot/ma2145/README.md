# MA2145: Integrated DF81 grouped journal portfolio and exact-size open

Apply instead of MA2137 or MA2142, not on top. The two-file diff is relative to pristine DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea` (engine `35aa81b3156f777d4d929b35fd3ea93998caff60`), producing engine `9acd57b1f44d5861732089a255e30c0c90d93874`.

The bundle adds the independently verified MA2142 initial group allocation to MA2137. Its oversized valid group control publishes 34,000 pieces, produces a 1,122,081-byte active group above the 1 MiB target, and checks original records and all 1,088,000 object bytes after reopen. This exercises the unchanged fallback and does not rely on the normal-group allocation measurement. The 144 proof/layout rows and 54 signed responses stay exact; 22 focus, 20 race, both Linux builds and fresh portable application passed. No format/default changes or experimental compaction patches.
