# Large stored ZIP range allocation reference
Actual native canonical ZIP mixed archives with 24/48MiB stored real tool-derived payload plus genuine owner source deflated, native staged whole archive proof, canonical body ordinary commit/reopen, actual stored segment and exact selected range SHA all pass; native deep. No native source change yet.
Median of two local runs per arm/range, SHA writer (no output buffer):
- Full24MiB stored: stock allocation54.84MB, bounded1MiB17.89 (-67.4%),4MiB21.03; wall48.17/48.73/58.14ms; actual logical body calls1→2, bytes24→32MiB (tail prefetch reads beyond exact stored span).
- Full48MiB stored: stock105.19MB,1MiB17.91 (-83.0%),4MiB21.05; wall99.95/98.71/95.37ms; calls1→3, exact48MiB source bytes all.
- 4KiB and1MiB selected controls allocations identical ~16.8/17.9MB from existing16MiB read-ahead, no material candidate change justified. One source call and16MiB source bytes each. Wall noisy.
Strong bounded allocation opportunity for entries exceeding current16MiB ahead window, but simple chunk loop can overfetch tail under existing zipAhead.load. Next exact native candidate should reuse an exact 16MiB cover per span and preserve original small path, test full native archive/partial ranges and body work. No remote/nested throughput or new wire claim; existing DF107 seek unchanged.
