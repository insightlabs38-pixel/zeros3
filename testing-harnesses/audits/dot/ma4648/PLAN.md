# MA4648: resolve ext4 process write-accounting variation

The MA4628 focus holdout had identical retained file blocks but higher
scratch-arm restore page-dirty attribution in one process. Interleave
stock/scratch across three fresh runs per arm on verified ext4, using
an exact compiled test binary per arm. Preserve the same signed reads
and pointer to physical footprint. Add Linux bytes passed to write
syscalls, syscall counts, and cancelled writes. These are separate
process-level metrics; do not equate them with physical device writes.
The sandbox denies syscall tracing; do not attempt a workaround.
