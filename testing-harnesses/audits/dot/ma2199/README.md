# MA2199: Request-local versus shared disk-write scratch

Nine interleaved pairs/triples of cold fill and warm disk restart on the MA2196 fixture (108 signed exact ranges, every physical cache image identical). The third arm keeps scratch only for an individual network-fill run or a seed call; it does not cache cross-request buffers.

Cold fill, paired medians: shared pool allocations 0.845× (9/9 improvements), wall 0.889× (7/9); run-local allocation 0.995× (5/9), wall 1.062× (4/9). Stock and both candidates write the same median 77 pages and request the same 1,261,568 origin bytes. Warm restart never writes cache pages and gets no origin bytes; median allocations are near parity. Do not select run-local scratch on this evidence; examine a hard-bounded pool that can reuse across short runs.
