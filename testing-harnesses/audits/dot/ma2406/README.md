# MA2406: wide-anchor holdout and actual eviction victims

MA2402's compact policy was sensitive to working-set shape. Add a stricter treatment that asks whether one of the first two existing ready anchor indexes would actually survive the narrower build, respecting their existing rank and release order. Keep stock, always packed and direct-fit controls at the two pressure caps, and stock/two adaptive controls at 144 MiB. This initial holdout measures deterministic builds and exact results; timings from one pass per shape are descriptive only.

The fixture starts with the [official curl 8.24.0 source release](https://curl.se/download/) and holds its original uncompressed 26,204,160-byte TAR. Its four versions change a bounded set of regular-file payload bytes without changing headers, sizes, or tar validity. This is a real-source constructed holdout, not four independently released archives. SHA-256 for the downloaded archive is pinned in `curl-release.sha256`; use `bash ma2406/fetch.sh` to acquire or check it. Force one stated 64-byte anchor-density setting and disable structured representation proposals to isolate the windowed path; this is not a claim about the default-density optimizer. All eligible anchor tables use seven-byte slots when compact. Require identical serialized authority records, exact surviving bytes and independent deep verification.


The first holdout invocation correctly failed its coverage assertion: the stock size cutoff still selected the in-memory encoder for the 26 MB release. The corrected test lowers only that test cutoff to 20 MiB (while retaining the stated density and ordinary frame sizes), so it measures the intended seven-byte window-index lane. No policy or cutoff change is proposed.


## Result: no resident-layout policy change

All eleven holdout runs preserved exactly the same serialized authority records and readback, with successful deep verification. The explicit victim-order guard passed. At 72 MiB every arm built six indexes with no hits; at 96 MiB every arm built five with one hit. Forced seven-byte layouts reduced charged peaks only (60.89→59.84 MB and 95.45→93.35 MB respectively), not the number of rebuilds. Both adaptive policies selected no compact builds at either cap, even when the new policy could reason about the first two victims. At 144 MiB stock and both adaptive arms built three and hit three; neither adaptive arm packed.

This is an evidence-backed restriction: the compact 36 MiB zstd-source result does not generalize to this new valid TAR and width. Keep stock resident slots and retain the already-qualified transient staging patch separately. No default density, cutoff, verification or persisted-format change.
