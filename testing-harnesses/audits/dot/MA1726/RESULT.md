# MA1726 | Caller-owned scratch for small local block tables

Test-only inline arrays for up to 16 entries in a local narrow-read block table. The parser reads and validates the same bytes; larger tables and other paths use the unchanged dynamic allocation. All 384 signed range bodies are exact on B5 and release-source fixtures.

Allocation bytes are essentially flat in complete signed reads. At 4 KiB, B5 blocked 2.806 to 2.766 MB and release blocked 3.014 to 3.007 MB; 64 KiB results do not establish a repeatable win. This is a smaller lever than payload range selection or read geometry. Keep the experiment, not a new production scratch path.
