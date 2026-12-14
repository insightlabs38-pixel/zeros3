# MA2914 · Price stat wrappers on the live grouped signed route

DF91's active group refresh needs only open-file length, but calls
File.Stat and creates an os.FileInfo. Compare native stock,
SyscallConn.Control with Fstat, and an explicit lifetime-protected
Fstat on the existing open handle. Always perform the same stat
and stale size/error check. Preserve group index RLock, sealed
successor path, reload and every external refresh rule.

Fresh ext4 cohort: true one-piece, wide and no-authority objects
in a store with an active group. Force 512 exact signed range
responses per arm/batch, count active stat calls and vary order.
No direct descriptor reuse or production modification in this
stage. If timing is neutral, hold even if interface allocations
fall. A clean selection needs positive external-tail and
producer/build validation.
