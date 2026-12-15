# MA3457: clean exact lost-suffix reservation, allocation only
After the writer already verified a contiguous authenticated redo
range, reserve its exact declared extent when at least 64 KiB and
representable. Keep small/fallback growth, the original content
concatenation and one write/truncation/sync. Gate against actual
small and large lost journals, exact signed responses, prior
refusal and durability cases, both Linux builds and inverse.
The MA3452 A/A controls disqualify general time and CPU claims.
