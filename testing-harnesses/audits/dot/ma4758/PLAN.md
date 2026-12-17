# MA4758: do not round the final singleton of an already-grouped run

Derived from the exact 96-record pinned corpus in MA4754. A strict
contiguous run may split into several bounded spans, with the final
record alone. Stock fallback reads a full page or more for that final
record. Directly authenticate the singleton only if earlier records
in this already-eligible run were grouped; a sole live record still
uses stock. Test 1/21/22/43/64 surviving records around the 128 KiB
split, normal/race, exact output pack IDs and signed history. Report
actual source bytes/GETs, not mixed-layout or WAN improvements.
