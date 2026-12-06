# MA217 reproduction

Use Go 1.27.0 and ext4 with 4 KiB blocks. Start with cumulative MA216
raw 2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93.
Run code/layout.go against that exact source and its standalone binary,
staging disposable files only in an empty scratch directory. The test
prints allocated blocks after sync and exact-reopen hit/miss checks.
Mode slots=0 is inline, -1 same-format marker-first, and 32/512 are
tag-sector widths. Miss payloads as well as valid hits are scored; the
data bytes are real inputs, distribution is synthetic.

Apply patches/cache-layout-preview.patch at zero fuzz. This lab only
selects ZEROS3_MA217_LAYOUT=inline,tag-first,grouped before test process
start. Use code/persistent_test.go.txt as ma217_test.go and set
MA217_INPUT to pinned unmodified source. Run TestMA217Persistent* under
race. Check four normal focused root tests without weakening a format
assertion: DF22RemoteRangeFaults, DF23RemoteSpanRaw,
DF23DiskCacheRestart and DF23DiskCacheEviction. The two format-specific
new faults check marker/data byte corruption and other affected slots.
MA202 physical-accounting semantics remain unchanged.

For probe windows add patches/streak1-ablation.patch and call
TestMA217NativeWindowProbes with code/window_probes_test.go.txt installed
as a test. Each process uses one fixed mode from above or streak1; the
memory scratch state is per window. Run window timings only on separate
processes and preserve the individual cohort results. Syscall overhead,
CRC, memory clearing, and filesystem zero-fill are not decomposed.
No library dependency, simulated signed peers and no real external S3.
