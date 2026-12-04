# Reproduce MA32

Use an unmodified Go test tree at DF37 `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`, Go 1.27.0, Linux amd64, Python 3 and scratch next to the untouched zeros3.go. Baseline engine SHA-256 `24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1`.

    bash code/screen.sh /path/to/DF37-root-tests
    bash code/extended.sh /path/to/DF37-root-tests
    bash code/cumulative.sh /path/to/DF37-root-tests /path/to/LR20/patches/df37-sized.patch
    export MA32_SELECTION='<exact list in the closing report>'
    bash code/run.sh /path/to/DF37-root-tests compile selected
    bash code/run.sh /path/to/DF37-root-tests exact selected
    bash code/qualify.sh /path/to/DF37-root-tests selected

The scripts use test-only Go overlays and never edit the tested source tree on GitHub. The patch runner applies independently to a fresh scratch copy and compares source bytes. The native TAR is generated deterministically and all four signed ranges assert the real representation counter before accepting bytes. The cumulative lane uses independently reconstructed LR20-only and LR20+MA32 sources; it is not compared to an unrelated earlier baseline. Normal deferred tests use existing durability/checkpoint hooks on isolated stores and ordinary accepted writes; no production or external endpoint is targeted.

The dormant-store runner creates its own fresh 4,096-object conventional store. Re-running fixture creation requires a new scratch root or removal of only that disposable fixture. Whole Verify and reachability are timed separately from the isolated miss observer. Outputs show total allocated bytes/op, not process RSS. Continuous noisy-host latency or intentional hostile load is not tested.

Run `bash code/core.sh /path/to/DF37-root-tests` to rebuild the recommended core without the range allocation/latency tradeoff. The accepted core flags are `probe,noroot,gate,fifo,queue`. The tested wider comparison adds `ranges`, and the exact DF37+LR20 cumulative diff is a separate artifact, not a patch to apply on stock.
