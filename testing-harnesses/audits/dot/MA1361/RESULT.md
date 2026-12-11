# MA1361: fuse the final ZMF4 reference materialization passes

The prototype leaves outer and row validation unchanged. When the
caller requests materialized chunk refs, it assigns lengths while
writing digest text to the existing shared allocation, rather
than rereading every row for the length. All accepted DF71 edge
manifests matched across text/reference modes, as did wide rows.

At 1,024 rows the median was 44.2 → 44.6 µs and allocated bytes
were identical. At 8,192 rows the median was 1.07 → 0.88 ms
with equal allocations and five of seven timing pairs faster.
Single-row timings were small and mixed. The widest timing may
include different GC work despite identical byte counts.
Run a separate GC-controlled comparison with a no-ref control
before selecting a patch. This is full-materialization work;
LIST's no-ref path does not change.
