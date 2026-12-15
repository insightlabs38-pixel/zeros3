# MA3780: qualified cache-disabled one-read namespace open

This clean optional DF106/107 patch shares page and row checks
with the ordinary verifier. It reads each generation page once
when application caching is disabled, still hashes the entire file
in order, and preserves digest-error priority. The ordinary
cache-seeded 16 MiB path, journal binding and formats are unchanged.

Seven ordinary and six race groups passed: exact actual reopen
at both cache sizes, footer rejection, history/multipart/legacy
fallback, damaged frames and checkpoint cuts. Linux amd64/arm64,
single producer identity, exact forward and inverse all passed.
MA3764 prices logical read bytes on a real full reopen, not disk
I/O. This artifact and the earlier DF104/105 history plan patch
have different pinned owners; do not stack the stamps blindly.
