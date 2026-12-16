# LR1018: DuckDB 2.0.1 rereads the tail through this file adapter

Repeat the 36 pinned 1.4.2 query/profile/fixture cases with DuckDB
2.0.1, holding writer, SQL and data exactly constant. All query results
matched. Six complete request traces and twelve footer replay panels
were identical; the other differences are saved.

With default or forced prefetch on, both versions first read 16 KiB.
The 1.4.2 follow-up reads only the missing prefix; 2.0.1 asks for the
entire footer body and repeats 16,376 logical bytes on both files.
Prefetch-off metadata still asks for the 8-byte trailer plus full body
in either version. These are genuine file-interface traces on a
Python adapter, not HTTP wire, OS disk traffic, or query elapsed time.

Replaying End-64 on the new overlapping requests gives 201,653 and
244,276 cold logical footer bytes. Aligning a 16,376-byte body tail
reduces that to 152,493 and 195,116 bytes, but the client overlap
remains and the wider file touches five frames rather than four.
With ideal reuse the underlying body union is still unchanged. The
new reader rules out a universal no-overlap optimization; it does not
erase the narrower tail's cold byte benefit. [MA4230](../ma4230/PLAN.md)
tests both observed request pairs against the native engine.
