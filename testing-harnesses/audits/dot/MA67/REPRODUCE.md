# MA67 reproducibility
Use Linux, Go 1.27, Python 3, a fresh writable copy of this directory and a read-only clone containing DF39. The harness builds its archives and stores itself. Compiler GC tuning controls compilation only for the check command; set GOGC back to its default for timing. Pick allowed CPUs with MA67_CPUS and align GOMAXPROCS across variants.

    bash tools/reproduce.sh /path/to/zeros3 patch
    bash tools/reproduce.sh /path/to/zeros3 check
    env -u GOGC GOMAXPROCS=4 MA67_CPUS=2,3,4,5 bash tools/matrix.sh stock deep
    python3 tools/summarize.py raw

The generator outputs clean patch files before adding the test-only gzip observer. No test points at a live store. Pair files retain execution order and Go's raw alloc/IO data. Whole and range timings are file-backed local canonical sources, not signed-HTTP latency or remote S3 measurements. Digest proof and authority lifecycle are tested separately.
