# MA1082: single-group ownership does not pay for a new default

After MA1081, allow a byte slice into a preverified native group only when a complete fixed-width nonboolean page fits and the getter returned a fresh owned array. The generic getter remains ineligible. Preserve cursor positions, component fetch order, validation and exact whole/range outputs.

For wide plain and Snappy, 866 borrowed spans saved 886,784 bytes of copies per whole replay, but total allocation fell only 0.8–0.9% and timing was flat. The Arrow hard-codec files had only three loans (9,976 B) per complete file and none in the tested short ranges; the surprisingly large apparent Brotli allocation change cannot be attributed to those three loans. Whole LZ4 timing regressed in this pilot. Both exact/native and race receipts passed, but do not add an ownership exception or cache to the default. A higher hit share would first require different group placement, a separate tradeoff.
