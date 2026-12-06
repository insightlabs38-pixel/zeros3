# MA107: DEX traversal and exact cursor integer fast paths

Next contiguous window covers managed geometry and the DEX source cursor/walker, with ancillary reads of native variable-width fields. Recheck the latest genuinely closed upstream before claiming; do not build on in-progress development state.

- Sample actual ULEB/SLEB widths and cache-window boundaries from the native source, including DEX walk loops, header checks, type lists and debug/class data. Use existing authentic releases including AntennaPod and held-out controls. Decide whether small field reads justify a cached one-byte or wider lane.
- Measure a cached-only fast path that borrows bytes already inside the valid bounded source view. Do not prefetch extra physical bytes or adjust errors, fallback, consumed offset, cursor budget or optional nil semantics. Cross-window, prior-failure, geometry, configured-limit and exact varint controls are required.
- Independently inspect fixed table width dispatch and reuse of section cursor metadata on repeated passes. Preserve declared and computed order. Do not retain speculative changes if geometry or source read traces disagree.
- Require same native component wire and reconstruction, targeted race and ordinary test qualification, and separate actual physical read trace. More than one opportunity may remain beyond the first positive. Publish only audit/dot.
