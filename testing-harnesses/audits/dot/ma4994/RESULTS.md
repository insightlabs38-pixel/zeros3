# MA4994: exact protected-root union retains less backing capacity

Extracted stock Go merge and three alternatives returned the same sorted
IDs and earliest-root sizes across 210 shapes plus explicit tie and empty
controls, normal and race. No production root decoder or collector changed.

For 12 identical 8,192-row roots, per-merge ordinary allocation fell
3,932,352→1,736 bytes and the median 9.40→0.41 ms with exact duplicate
collapse. Across 12 simultaneous outputs sharing the same preloaded input
runs, the stock retained 47.19 MB of additional heap; the duplicate arm
returned the original checked array and had effectively zero incremental
retained output heap. This doesn't avoid decoding or retaining input runs.

With near overlap rather than equality, the separate conservative
capacity hint cut additional retained heap 47.19→6.68 MB and allocation
3.93→0.56 MB. It saved no heap on interleaved disjoint runs. On the pure
different-size control the same IDs still use the first root's sizes and
cannot use the exact-duplicate shortcut. The 2×64 narrow control has no
useful change. Ordinary time is isolated, not backup/collect wall time.

MA5002 plans genuine signed unchanged-root backing and protected restore
tests. Hold both early ingestion and reserve hint for separate proof;
LR1234 shows why immediate merging every root can cost more writes.
