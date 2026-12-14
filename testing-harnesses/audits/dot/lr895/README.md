# LR895: Ordinary curl release history does not transfer the stripe gain

[Six official curl releases](https://curl.se/download/) from
8.19.0 through 8.24.0 were read from pinned LR737 fixtures.
Extract exact compressed bytes, original uncompressed tar bytes
and large changing members across matching paths. Collapse exact
whole-body duplicates globally as a body-roster verifier would.
The census uses actual SHA-256 identities of the 32 KiB pin-grid
pieces and a bounded modeled LRU. It does not run the verifier.

At 128 KiB, stock sequential and width-eight both request
799 pieces for compressed archives, 4,629 for tar,
and 1,893 for 523 distinct changing members in digest order.
Giving the model an oracle to group by matching member path only
takes 1,875→1,872 calls at this cap, for 98,304 modeled bytes.
Larger pool controls and raw input hashes are in the receipt.
No archive representation was changed.

This negative control limits the [LR894 native pin result](../lr894/README.md).
Even a stable file name is not evidence of identical piece offsets
across revisions. Use actual append-like or otherwise strongly
aligned references for a narrowly guarded next experiment. No
elapsed time, device I/O, or product recommendation follows from
the model. Reproduce with `python3 lr895/curl_alignment.py lr737/fixture`.
