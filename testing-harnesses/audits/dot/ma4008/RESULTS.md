# MA4008: separate runs, one ephemeral file

The 240,000-record, 55-run fixture had 56 live input-spool
descriptors before merge versus two after packing (scratch and
run file). Smaller 2, 8 and 7-run fixtures went from 3, 9 and
8 to two. No-spill remained zero. Exactly the same ordered
8.64 MB run stream emerged on the wide-roster fixture.

All five stable sorting geometries matched, ordinary and race.
A shortened individual section was rejected without reading into
the next section, and cleanup removed both temp files. Real
managed DEX/CLR lifecycle passed both modes. Timing was mixed
across sizes; 55-run was faster in the four non-observer passes,
but the smaller shapes were not consistently faster. Per-run
buffer counts and logical run bytes are unchanged, and there was
no intermediate merge pass. Only source-spool descriptor pressure
is established, not process-wide limits, native latency or storage.
MA4038 is the independent clean qualification.
