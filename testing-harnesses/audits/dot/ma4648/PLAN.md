# MA4648: resolve ext4 process write-accounting variation

The MA4628 focus holdout had identical retained file blocks but higher
scratch-arm restore page-dirty attribution in one process. Interleave
stock/scratch across four fresh runs per arm on verified ext4, using
an exact compiled test binary per arm. Preserve the same signed reads
and pointer to physical footprint. Add Linux bytes passed to write
syscalls, syscall counts, and cancelled writes. These are separate
process-level metrics; do not equate them with physical device writes.
The sandbox denies syscall tracing; do not attempt a workaround.

Linux documents `write_bytes` as page-dirty accounting, not a device
trace: [proc I/O counters](https://docs.kernel.org/filesystems/proc.html#proc-pid-io-display-the-io-accounting-fields).
Use the four paired observations, not the one preliminary restore delta,
to judge whether the process-level difference is repeatable.

Require the same Go 1.27 source walk fingerprint (1,047 files, 12,593,481
payload bytes) before either repeated arm.

The first runtime attempt lacked GOROOT because the portable test
executable used -trimpath. The launcher now supplies the already
fingerprinted toolchain root at runtime, preserving both successful
compiler artifacts; no paired measurement had completed.
