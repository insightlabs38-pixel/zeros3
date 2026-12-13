# MA2794: the persisted-row copy was real, but not the only allocation

Native owner, identical owner placebo, MA2788's pointer-return
shortcut, and a value-return selector. Eight rotated comparisons in
each cache lane. All 20,736 signed wide responses matched source bytes,
and routing-row counts/cache hits were identical. Pack files unchanged.

For 288 real hot records, the standalone primary selector dropped
576→288 allocations. It selected exactly the eager first descriptor,
including synthetic retired-roster and miss controls. Cold signed
batches removed the pointer arm's extra ~7–9 KiB allocation, but
median CPU did not improve reliably. The cold uncacheable first pass
was 1.116× for the value arm, while the identical owner placebo was
1.069×. Some warm improvements occur where both arms read zero
persisted rows: do not attribute them to the locator.

Keep standard `packPrimary`. In disassembly, mapped and file-backed
row reads still share one allocation before the branch between
`copyRow` and `ReadAt`. Isolate mapped row scratch while leaving
all CRC, row position, bounds, and failover checks in place.
