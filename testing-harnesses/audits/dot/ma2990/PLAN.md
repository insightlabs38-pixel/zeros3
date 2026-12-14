# MA2990 · Order freshly verified DF93 manifest reads by their physical packs

After root-ordinal compaction, test a separate read-side
opportunity: the request still opens a pack when its worker's
eight-handle cache cannot serve the next manifest. Use a stable,
read-only locator snapshot as a scheduling hint: compare
existing order, pack+offset order, and linear pack grouping.
Each actual read retains the normal locator lookup, verified
header/digest, and fallback. Writes, packs and wire rows
are unchanged. Include contiguous and interleaved publication
fixtures, signed row equality and A/A. Separately count actual
pack handle opens rather than treating a grouping as a win.
