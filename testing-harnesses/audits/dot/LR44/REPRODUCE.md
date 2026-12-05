# LR44 reproduction

Require Linux, Go 1.27.0, and a local Git checkout containing DF39. Run
from a writable copy of this folder. The source SHA and gofmt fixture SHA
are checked; the Go source holdout concatenates the first 1 MiB of sorted
non-test compiler source files from the matching toolchain. Neither is
executed. All other archives have controlled standard-library generation.

    bash code/reproduce.sh /path/to/zeros3 Exact
    bash code/reproduce.sh /path/to/zeros3 Bench
    bash code/reproduce.sh /path/to/zeros3 Bounds

Timed runs use paired local measurements; packing uses the genuine native
compressed pack builder and verifies exact readback. The cold-plan benchmark
does not clear the OS page cache. It reconstructs a new verified plan for
each request by reading through the actual pack resolver. Report filesystem
allocated bytes, logical bytes and decoder time separately.

The only engine transformation extracts the unchanged semantic validator for
reuse and instruments pre-admission size in a test-only build. Legacy acceptance
is still run, and alternate metadata only runs through isolated harnesses.
Paged metadata has separately authenticated directory and page records; a
missing unrequested page may leave isolated verified ranges available but
must fail whole verification. Keep existing live format gates intact.
