# Reproduce LR103

Use Go 1.27 on detached DF44 plus selected patches through MA165
(9b6538480da257853a41da2b1d2e23496fb307b82ed96879ada2cf2a91bae540).
Generate zeros3.go from BASE with code/gen.py. Copy code/wrapper_test.go,
loose_test.go, controls_test.go, and mix_test.go. Mode 0 is MA165,
1 bounded no-stat, 2 stat-guarded. Start the pure loose and parallel
fixtures with ZEROS3_DIRECT_PACK_MIB=0 and ZEROS3_INGEST_ABLATE=nopipe.
TestLR103MixedNativeCompletion sets per-fixture layout and verifies both.
Use P4 and GOGC=73; the P2 tight run uses GOMEMLIMIT=24MiB, the parallel
fixture GOMEMLIMIT=48MiB. No remote services involved.

To reproduce the preview, run code/preview.py BASE, gofmt, then add
preview_test.go and wrapper_test.go. It is independent of the test-only
switches and not yet selected. Test race on exact local read and ownership.
