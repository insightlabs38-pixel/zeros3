# MA3475: qualify verified native decoded scratch only
Exact DF104/105 close source. Grew no handler-owned buffer based on
the announced stream; the decoder retains only its last successful
DEFLATE output as private scratch, with unchanged encoded/decoded
length and content digest verification. The CAS batch stages bytes
synchronously, so reused storage cannot alias later pack writes.

Normal seven tests, race six, both Linux builds and an exact patch
inverse. Actual signed cold staging tested two independent batches,
50 distinct records total: 40 DEFLATE and ten raw, including
maximum 256 KiB decoded frames. All full bodies read back after
multiple real stage flushes in each lane. Existing authenticated
prefix, malformed-frame, interrupted-resume and wire-choice tests
also passed. At most one prior decoded buffer per active stream,
at most 256 KiB each with the existing 32-stream gate; that is a
structural bound, not a peak memory measurement. MA3456 was a
different allocation trial and its exact ratios do not automatically
apply to this clean implementation.
