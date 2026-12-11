# MA1533: binary live set in cold-offload planning

**Qualified standalone**, based on DF71/72
`7f46a23d99a45afe261c205eeb7067023cfeaf32`, engine blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`. Use the zero-fuzz
`offload-planner-binary-live-set-df7172.patch`.

Keep the same liveness scan, errors and cohort observer; consume
the binary digests already retained by the scan for pack usage.
Do not materialize a hex map only to reconstruct those digests.
Order, metadata protection, stubs, budget and format unchanged.

[MA1529](../MA1529/RESULT.md) measured 26–27% less dry-run allocation
across four cells, and [MA1531](../MA1531/RESULT.md) repeated about
27% on a 192-pack history holdout. No latency claim for actual upload.

Clean native normal suite passed five focused cases: producer seal,
actual signed upload/offload and reopen (60 ranges), read/recall/collect,
retirement through GC, and raw remote spans. The four runtime cases
passed under race, again including 60 exact signed ranges. Both Linux
amd64/arm64 builds passed; producer digests unchanged. This is not a
full root suite. Borrowed-digest observer work is a separate follow-up.
