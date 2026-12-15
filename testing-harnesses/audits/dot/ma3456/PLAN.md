# MA3456: reuse decoded storage for signed compressed streams
The receiver already reuses the raw wire buffer and stages contents
synchronously into files; flush workers retain paths, not the caller's
byte slices. Try lazy reuse of decoded scratch only for DEFLATE, on top
of identical wire-scratch settings in both arms. Keep full decoding
and SHA checks. A fresh compressed stream must cross several actual
staging flushes and retain every independent body. Then price warmed
signed compressed streams and the existing verified-prefix/error cases.

Compare lazy growth and exact pre-reservation from the already validated
plan. Force repeated actual CAS flushes on new content in both modes;
price neither as a raw-path memory change.
