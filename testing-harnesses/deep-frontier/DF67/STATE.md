# DF67 state

- Owner token: 7629fad6b5e2a1d66afa767861d580dc
- Baseline: research/next 097a411a83bf7e7a323ddc16d3c9f05e929b0b40 (DF65_COMPLETE DF66_COMPLETE DF65_DF66_INTEGRATED)
- Lease until: 2026-12-10T18:43Z (UTC) - pair coordination lease (DF67 is the DF67/DF68 integration owner)
- Status: DF67_READY, candidate cf820f4c4a52b30e93d349ef3948f0a8dc210b8a (engine zeros3.go a7a48485…); waiting for DF68_READY, then integration
- Changes: zeros3.go section 4d (seal-time body proof, block-read recovery scan, commit-path allocations, leader write buffer) and verifyPackExact split (verifyPackStaged); generated source map and rgProducerSource; zeros3_p3_test.go D61-T hook; new zeros3_df67_test.go, zeros3_df67_bench_test.go. No format or contract change.
- Qualification: focused 531 tests PASS (final binary); targeted -race 158 tests PASS; static PASS; Q60-1, FB03, B4 compared same-batch against the baseline, not worsened (README, raw/).
- Limits: seal wall of an adopted segment +15 ms per 26 MB (open −23 ms); held heap +0.4 KiB per paused 4 KiB request; locator publication and loose stat remain (IDEAS D67-L, D67-C).
- Integration risks: zeros3.go conflicts expected only in generated content (source map lines, rgProducerSource): regenerate from the combined source. DF68 (response serialization) shares no function with section 4d.
- Remaining: DF68_READY (research/df68 not yet claimed at 13:12Z); integration on research/df67-68-integration; publication to research/next.
