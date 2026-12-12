# MA2142: Bound initial active-group allocation

The grouped authority loader already stats files. For a normal unsealed group at or below its size target, read the stat-bounded snapshot into one slice instead of repeatedly growing it. Verified sealed groups, oversized fallback, parser/CRC, offsets, and treatment of an EOF-short snapshot are unchanged. No on-disk or configuration change.

[MA2138](../ma2138/) measured 49% fewer allocated bytes in a 526,416-byte active group alone. [MA2140](../ma2140/) measured 31.5% less allocation across seven paired real store opens followed by the first exact object read. The smaller active entry-slice reuse experiment was not selected, nor was any change to the compaction read buffers.

This stand-alone patch applies to pristine DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine `35aa81b3156f777d4d929b35fd3ea93998caff60` before and `5d62c717368bfd93f386e0c35aa254c6be306514` after. Nine focused tests and seven race checks passed, including grouped lifecycle, rollover, mixed legacy, concurrent writes and active-group reclaim. 144 proof envelope/layout rows and 54 signed responses were exact, both Linux builds and fresh portable application passed. This is independent of MA2135/MA2137; regenerate producer identity once if combining from a clean checkout.
