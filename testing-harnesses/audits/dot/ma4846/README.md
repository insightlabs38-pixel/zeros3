# MA4846: qualified one-scan catalog scratch carry
Standalone forward/inverse for pristine DF123/124, one clean producer
stamp. A snapshot catalog scan allocates verification scratch lazily and
shares only the buffer within that scan. Every descriptor and applicable
page is still read and verified according to the same rules. No changed
cache scope, durable format, response bytes, or issue ordering.

- Ten ordinary and ten race groups passed. Actual signed catalog test
  compared 36 concurrent replies per lane against typed canonical output
  over legacy, shared-page, and spread-page rosters. Point summaries,
  changing descriptors/pages, graph and root memo checks, and shrinking
  buffers passed.
- Three focused retire-all owner groups passed. Linux amd64 and arm64
  passed. Binary receipts and both forward/inverse hashes verified; full
  forward and inverse reconstructed exact expected bytes.
- Allocation and latency evidence is the separate [warm holdout](../ma4840/RESULT.md),
  not a cold-list claim. This change is independent of the show writer
  and portable-frame hash alternatives. No upstream merge was made.
