# FITS PLIO_1 actual scientific integer-mask decoding

Primary NASA/GSFC tiled image convention v2.3, section 6.3:
https://fits.gsfc.nasa.gov/registry/tilecompression/tilecompression2.3.pdf
IRAF V2.12 notes, PLIO Changes:
https://iraf.readthedocs.io/en/latest/releases/v212revs.html#plio-changes

Independently implement the published eight-instruction semantics, retaining exact raw integer values. The modern producer identifies the seven-word line-list header and 15-bit split length, rather than treating its first word as a data instruction. Original pinned NASA/CFITSIO-produced prior 4188 corpus includes six actual image-derived PLIO containers, 594 actual tile payloads, 2,247,364 original retained pixels, 1,979,796 exact wire bytes. All independently reconstructed tiles compare exact to the original FITS integer image; the prior external CFITSIO full-image oracle also matched. All actual source operations except absolute-value command observed, with the remaining command independently controlled in 4269. No claim of original uncompressed FITS header reconstruction, calibration, null semantics, or general format adoption. Exact reference replay0.
