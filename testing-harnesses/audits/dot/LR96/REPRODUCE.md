# LR96 reproducibility

Use the MA158 cumulative source (636742b5…149d8) and Go 1.27.
For the isolated tests use MA158's parity_test.go, native inputs,
and virtual.go (from virtualgen.py plus gofmt), then generate
extra.go with fastgen.py and periodic.go with periodic.py. Add
the matching LR96 *_test.go files. Generate a separate trace file
with profilegen.py using the same virtual.go. For timing use either
*_bench_test.go.fixture as bench_test.go, one at a time, not both.
MA158_CORPUS points to the LR92 corpus for isolated tests.

For fresh native data use the LR94 extra Spark and Zookeeper
artifacts and keep go-exec/openssl inputs colocated. Generate a
new scratch baseline and each variant's engine with integrate.py.
Arguments: baseline, gofmt virtual.go, either 'none' or gofmt
fast generated source, and the decoder name (lzrcVirtual158 or
lzrcVirtualFast{Copy,Prev,Both}196 as appropriate). Build separately
with native_fresh_test.go; alternate pinned test binaries. Recheck
stock against copy-only with MA158's native_range_test.go. Each test
must check the whole output and authenticated requested spans.

Do not add copy-only-preview.patch to the selected chain. Rebuild
the read results with src/summarize.py raw. Reports are shaped
local/native or direct decoder microbenchmarks, not fleet p95.
