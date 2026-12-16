# MA4458: intermediate fixed readahead is not monotonic
Verified same 27 signed slices on the higher-delay controlled link.
Three Latin-order trials, ordinary and race. 256 KiB needs ~104.7 MB
and 119 GETs. 1 MiB needs ~112.0–112.6 MB and 88–89 GETs. 4 MiB
needs ~114.2–115.2 MB and 67–71 GETs. The 1 MiB ordinary arm was
faster in all three pairs than 4 MiB, but race does not sustain a
clear time win. Comparing fewer requests alone would miss the byte
reversal. No default; MA4460 isolates the adaptive minimum.
