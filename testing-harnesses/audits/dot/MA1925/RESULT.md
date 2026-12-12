# MA1925: A whole query avoids allocating directories it discards

The native query validates one 262,144-row catalog and 40 posting runs
with the normal threshold: only the newest 32 directories are retained.
All 12 query opens verified complete run digests, same old/new retention,
same bounded lookups on all 40 runs, and exact catalog values.
The candidate leaves old directories transient rather than decoding
them to a second allocated array and immediately dropping it.

Stock allocated 5.07 MB, no-retain 3.95 MB, and no-retain plus sized
scratch 3.87 MB. Median CPU 40.73 / 66.69 / 48.23 ms was sensitive to
large isolated outliers (the largest candidate sample was 312 ms).
Do not select a query-latency change from this timing. Repeat with
fresh processes before choosing the production scope; the existing
verification-only path is a separate contender.
