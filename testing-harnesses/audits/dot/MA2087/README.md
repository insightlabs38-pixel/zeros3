# MA2087: compact offsets in the shared compiled-frame cache

Compiled frame offsets generally fit in one 32-bit word, but windowed
bases can require larger offsets. Try one word for all offsets when
they fit, otherwise use exact low/high word pairs for the whole frame.
The word count already distinguishes the layout, avoiding an added
header field. Decoder semantics and program cache keys stay the same.

All 77 programs from genuine curl/nginx/zstd release files used the
narrow layout and materialized the exact native operations. Estimated
charged bytes: curl 39,968→35,360 (−11.5%); nginx 7,715→6,967 (−9.7%);
zstd 88,975→81,647 (−8.2%). Direct tests preserve the 4 GiB edge,
signed fallback and wide window offsets; DF42 native serving, windowed
and compile conformance passed. This measures resident program shape,
not an implied equal improvement in request latency or RSS.
