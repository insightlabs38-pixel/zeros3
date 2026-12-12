# MA2249: Standalone exact similarity-window streaming patch
Apply with zero fuzz to DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`,
engine blob `35aa81b3156f777d4d929b35fd3ea93998caff60`. Patched engine
`cbe917137a773e49c409c35f5b09a7f2b7eb2b5b`.

Preserve each 16-byte feature and its order. The standalone bottom-k stream
uses contiguous read-buffer bytes plus a 30-byte stack bridge for windows
crossing a read; no change to 1 MiB read requests or the original pool. The
combined fingerprint stream uses the lookback it already retains. The 32-byte
fingerprint recurrence, feature sampling, sketch selection and all long-lived
formats stay unchanged. Neither path adds an input-sized retained buffer.

Native file-backed qualification, five interleaved pairs per family and path:
bottom-k CPU ratios 0.689 nginx, 0.623 zstd, 0.686 curl; combined ratios 0.832,
0.757, 0.755. All 60 metadata digests exact against the preserved original
oracle. 140 paired boundary/short-read controls include both paths. Not a
whole-index speed claim. The separate native index-build follow-up prices the
real artifact write and decode overhead. See focus/race and Linux build receipts.
