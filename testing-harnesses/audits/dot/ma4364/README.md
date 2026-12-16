# MA4364: avoid reconstructing excluded SQLite split headers

Frozen DF117/118 source. With a real SQLite overflow page, 128
signed-address local component reads for a 256-byte body slice
allocated 1.784 → 1.260 MB (−29%). A 23-byte slice shows the
same 4 KiB/read saving. The independent prefetch guard saves
only 32 bytes on a one-page read; preserve separately.

Real and canonical geometry controls include header/body crossings,
two pages, tail, whole reconstruction and writer failure.
Normalized and race paths match original data, source read
transcript, prefetch width/addresses and writer calls exactly.
The slice reuses already verified body bytes; no I/O reduction
or HTTP speed claim. MA4374 separately qualifies the clean signed
structural path. No format or reader-security change.
