# MA2533: code real signed source response bytes, not synthesized rosters

Capture the complete stock native response to signed loopback requests.
Compare lossless gzip of that actual JSON with an experimental exact
roster table and gzip of the table. The table uses exact ordered length
and digest values, not whole-object identity, and expansion must recreate
every response byte. Include repeated release objects, a raw wide archive,
distinct small objects and ordinary error rows. The table and compression
are bench formats only; no changes to server encoding, authentication,
legacy fallback or response limits. Separate coding times from simulated
or deployed transport effects.

Result: all four actual responses reconstructed byte-for-byte.
Gzip alone reduced 188.4→5.7 KB on curl and 423.4→20.4 KB on CMake,
costing ~0.19 and ~0.52 ms warm encoding. On the raw wide release,
the roughly 62 KB roster exceeded the short repetition distance that gzip
can exploit across rows: 248→104 KB gzip alone, or 26.3 KB with the
exact roster table and gzip. The table made distinct small rows
worse (11.5→14.1 KB with gzip). Do not introduce a new roster format
unconditionally; first qualify plain one-round gzip transport on
the actual signed response, then consider alias-heavy wide-only use.
