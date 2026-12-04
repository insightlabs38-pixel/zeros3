# Reproduce MA22

    curl -fL https://go.dev/dl/go1.25.1.src.tar.gz -o go-1.tar.gz
    bash lab/reproduce.sh /path/to/zeros3 /path/to/go1.27.0/bin/go /tmp/ma22 /path/to/go-1.tar.gz

Use Bash, Linux amd64, Python 3 and Go 1.27.0. The source is the exact qualified DF32 commit, not the root tree of the audit branch. The authentic scan fixture reads bytes from the beginning of a pinned compressed archive without extracting paths. All native object storage and signed HTTP work uses scratch stores and loopback.

Patches are rooted at the pinned source and can be individually applied, or use patches/selected.stack.patch to apply the retained combination. The lab compares the exact stock implementation, alternates paired benchmarks, and checks the preserved combined diff against the independent generator. The native verification fixtures are outside production source. Test receipts are focused, not the whole repository suite.

The first worker fixture assumed the stock async dispatcher would never still invoke a callback after cancellation. It revealed that the slot and cancellation can become ready together, so it was changed before the screen to count work only after observing the callback context. The initial run remains archived. The separate read-path ablation's first build corrected a missing nil headers argument in its test helper. Neither changed engine source or published outcomes.

The initial race run recorded two failures of the aggregate-allocation assertion on the stock unknown-length large-stream arm, not race-detector reports. The new length-hint logic is inapplicable to that arm. The original receipts stay in raw/race-initial.log. The unchanged native peer-bound suite is still in both normal runs; the follow-up race command keeps the path-specific differential body tests and other concurrency coverage, without the aggregate-allocation assertion.
