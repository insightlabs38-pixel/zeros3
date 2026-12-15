# MA3578: raw-only assembly guard transfers, held narrow
Exact raw-only verified read scratch: arena belongs to each
in-flight slot, and a synchronous worker reuses just one.
Actual signed completion ETag, final bytes and canonical
manifest pass ordinary and race, plus stock real API checks.

11 MiB raw allocations: 12.21 -> 3.92 MB pipeline and
12.21 -> 1.72 MB serial, lower than both stocks 5/5 each.
Elapsed lower than both stocks 4/5 on each raw shape.
Compressed, true loose and 4 MiB raw are controls: no
reliable time win, and their allocated bytes stay within
stock spread. In particular the compressed no-reuse control
does not show the prior all-codec slowdown. Checked 164 pure
raw or 70 pure compressed refs and 58 small raw, versus zero
pack refs in true loose. Grid uses five pairs and two
stocks; not signed end-to-end timing. Clean MA3584 follows.
