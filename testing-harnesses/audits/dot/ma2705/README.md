# MA2705: bound stale heap work in whole-object verification

Apply `bounded-whole-verification-heap.patch` to sealed MA2682 engine
`f49307ea8eff969b10a2042093dfc12e7f6a265d`. Result:
`c0384497b24ef7e1b7c8ce029e976dab1ad9135a`.

Use typed next-use queue operations and remove expired candidates when
the queue exceeds twice the live set plus 64 entries. The live set,
selected reads, order, use counts and byte budget are unchanged. The
rebuild pays for a group of stale candidates rather than making each
future eviction revisit them.

[MA2698](../ma2698/README.md) measured the queue alternatives; this
stage exercises the selected method in the actual engine and compares
schedules for original tar streams and packed archive controls.
Separate scheduling research is not included.

Five focused and four race checks plus both Linux builds passed.
Producer closure sums were unchanged after refreshing the source stamp.
