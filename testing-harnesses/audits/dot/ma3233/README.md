# MA3233: Seal independent direct multipart XML on DF95/96

Exact owner e2a62797; stamped engine 0a4d5b8c0d1eb1a6cbdd38d7d8cc7ead04726bd8.
Port only the previously qualified direct emitter. It writes from
captured immutable rows using the same fixed schema, escapes, marks,
time precision and response headers, without allocating a second row
list or one date string per result. No roster or selector changes.

Eight selected tests each ran normally and under race, including
16 exact signed shapes per lane and MA3218's 336 total signed
responses with genuinely published wide rosters across reopen.
Both Linux builds, source identity and exact forward/inverse passed.

Three-repeat current-owner renderer medians (not HTTP):
- 1,000 parts: 765→166 µs, 881→188 KB, 2,030→1 allocations.
- 1,000 ordinary uploads: 1.64→0.18 ms, 833→156 KB, 1,030→1 allocations.
- 1,000 escaped uploads: 911→257 µs, 833→352 KB, 1,030→2 allocations.
- 16 parts: 10.6→2.45 µs; no reliable empty-page benefit.

Raw logs retain the timing spread. Effects are rendering-only; the
older MA2430 signed measurements are not new DF95/96 latency results.
Do not add the typed timestamp prototype's savings to this result.
