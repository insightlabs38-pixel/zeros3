# MA555: proof-only namespace iteration selected on the exact compact Parquet stack

Apply only [MA554 proof-only framing](../MA554/ma554-proof-only-framing.patch) above MA549, pre-generation abcc32c042084a6ec8cd74d0fdbd369a1416bc8a68e1d1e850b23628512087c4; selected 436cf2f15a1ef8aff88b66d24c16e73e8620d27758aca6206d3ff58d1d304fb8. The hot materializing row function, structural checks, independent payload checks and file/wire formats remain unchanged. No MA551 shared helper change.

Reopened baseline-generated frozen fixtures reproduced exact physical page hashes and complete LIST order. Full proof allocations on this exact composition are still 145,264 B on curl (previous matched 289,248 B), and 60,784 B on nginx (previous 78,336 B). Only full-check heap carries over from MA554's matched panels; no new CPU or serving rate promise. Thirty-two thousand seven hundred sixty-eight direct frame comparisons passed, as did generation damage/interior, hash-chain, Unicode/reopen, 17 unchanged producer witnesses and 490 signed Parquet checks (480 native partial, zero fallback). Focused race 30.730s, vet and standalone build passed. Full root suite not run.

[Receipts](receipts.log.gz.b64) (base64 then gzip), [page digests](tested-fixture-pages.txt), [canonical reproduction](../RECENT_DF50.md). Publication and selection are only on audit/dot.
