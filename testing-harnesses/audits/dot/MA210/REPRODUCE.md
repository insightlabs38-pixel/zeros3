# Reproduce MA210
Restore selected MA209 from ../RECENT_DF45.md. Use code/variants.py or
apply exact patches with zero fuzz. Copy MA208's native legacy test
helper and root store_test.go. Build normal code/seal_open_test.go.txt
in independent Go binaries for base/bounded/fused/combined.
Use ext4 and code/run.sh for the native matrix; change CPU masks for
your machine. Controls inherit the same exact J1 fixture, then build
1/12/36 tiny segments and 36 heterogeneous segments by real append,
checkpoint publish and seal. Launch the benchmark on those immutable
roots using the two checkpoint settings and worker counts. For >1 MiB
control, build code/large_fixture_test.go.txt in a separate scratch
tree instead of seal_open_test; clone the MA208 12,000-object seed and
use MA210_BUILD=1 MA210_PROFILE=large MA210_SEGMENTS=1, then benchmark
with the same four ordinary binaries (no build flag) and 2 workers.
Use files named native-<profile>-<segments>-<cp>-<workers>.log.
The cp suffix is from requested/test-asserted configuration, not the
printed closed Store flag. See analysis helper and exact receipts.
Concatenate native.tar.gz.part-* in lexical order before extracting.
