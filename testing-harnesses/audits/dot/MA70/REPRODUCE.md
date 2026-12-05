# MA70 reproduction

Use Linux, Go 1.27, a writable copy of this folder and a local clone that contains
DF39. Matching executable fixtures are generated with the MA69 recipe; these
files are data, not executed. The executable and engine source hash are checked.

    bash code/reproduce.sh /path/to/zeros3 Exact
    bash code/reproduce.sh /path/to/zeros3 Bench
    bash code/reproduce.sh /path/to/zeros3 Race
    bash code/reproduce.sh /path/to/zeros3 Root

For the timed receipts, use two exclusive nearby cores, GOMAXPROCS=2, no custom
GOGC for the test binaries, an interleaved A/B order and three runs. The four-reader
native cache experiment used four pinned cores. Source-derived digest checks
and exact CRC work are enabled. Standalone vet/build and focused native root
cases are not equivalent to the full root matrix. Neither immutable fixture
binaries nor build caches are included in publication.

For patch reuse choose an individual diamond: ring.patch, crc.patch,
crcvalidate.patch, shift-range.patch, seed-cardinal.patch or the composed
qualified.patch. Apply only to the recorded DF39 source or rebase manually to a
new head. Other named diffs are ablations. Cache and replay patches do not
depend on the LR43 admission experiments.
