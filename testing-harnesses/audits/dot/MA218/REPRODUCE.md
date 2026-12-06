# MA218 reproduction

Cumulative MA216 source 2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93.
Apply patches/segment-reclaim-preview.patch without fuzz in a scratch
native Go 1.27.0 test package. Use code/offload_test.go.txt as a test
source and build with -p=1 -buildvcs=false. Run TestMA218OffloadReplay
with ZEROS3_MA218_PAGES=0,64,256,512 and MA218_CAP_MIB=4,12; supply
MA218_INPUTS as name=path entries separated by colons. Use source,
standalone binary and system SQLite library; the holdout replaces the
standalone binary with a pinned Go toolchain binary. Expectations and
SHA-256 values are in raw/inputs.txt inside the archive. Re-use is
bounded to 8 MiB per input, includes generated layout controls, and
the traffic loop counts only cases where an object is long enough.
Use two logical CPUs; throughput is not a gate in this sandbox.
Root fixture sets up S3-compatible localhost, not outside endpoints.

Use code/trace_test.go.txt and run TestMA218NativeHistoricTrace and
TestMA218TornAndIdentity under race. Source LR82/raw/native-authentic.trace.gz
and LR82/raw/native-synthetic.trace.gz from the existing audit, decompress,
and supply MA218_TRACE. MA218_PAYLOAD is the standalone binary bytes;
traces retain real relative accesses but do not carry prior body data.
The extent test rechecks root-reported physical bounds after fsync.
Tiny extra sectors exist from ext4 extent bookkeeping; do not expect
the ideal block model to match each cell exactly.

The result is an isolated test patch, not tested production migration.
Whole-file remains the selected layout. The inherited F12 test still
asserts old logical accounting units and does not validate cap behavior.
