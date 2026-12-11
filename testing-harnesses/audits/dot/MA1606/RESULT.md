# MA1606: qualify multipart source-route ownership on the MA1605 engine

Identically stamped MA1605 engine, no source changes. Upload
three actual signed parts from a 12 MiB curl release stream and
complete with the ordinary fallback logic. Require full object
SHA-256 and exact signed ranges across both boundaries. The
remote memory cache is reset before completion in the offloaded
lane to ensure backing payload is exercised.

- Loose: all 109 source chunks read; no packed decoding.
- Warm DEFLATE: 109 source chunks; at least 16 verified decoded
  records required (trace confirms 109).
- Offloaded cold: 109 source chunks and decoded records, positive
  transfer from the in-process S3-compatible origin (about 2 MB).

Six signed ranges passed in each focused and race lane. This is
source-path and ownership evidence, not a remote speed benchmark.
