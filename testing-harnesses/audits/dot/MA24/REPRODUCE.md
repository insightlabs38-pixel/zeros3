# Reproduce MA24

Linux, Bash, Python 3, Go 1.27.0, exact DF32 source history and input archive. Obtain `go1.25.1.src.tar.gz` from the [Go releases](https://go.dev/dl/go1.25.1.src.tar.gz); expected archive and generated path-list hashes are checked before the complete runs. No network accesses are made during the tests other than native authenticated loopback. Stores use temporary directories and fixture-only credentials.

    bash lab/reproduce.sh /path/to/zeros3 /path/to/go /path/to/scratch /path/to/go1.25.1.src.tar.gz

The runner generates stock, independently isolated variants, first full stack, comparison stack, and selected patch. It has five alternating repetitions per primary arm, five per post-hoc arm, three closures per authority fixture, targeted race checking and exact full-level stock comparison. Preserve the environment and scratch cache when tuning if you want directly comparable times. Cold resident heap and whole-device peak are distinct.

`patches/selected.stack.patch` is the exact intended combination for the pin, not a change committed to the root engine. Component patches are independently generated against the stock pin; some share fold/build context and must not be cherry-picked over each other. `alternatives/` are unpromoted evidence. The runner reconstructs patches and checks application and reverse equality. Historical binaries in the signed authority check are built from immutable repository blobs, not remote binaries. No external Go modules or datasets are required beyond the source archive. Full root suite was not run.
