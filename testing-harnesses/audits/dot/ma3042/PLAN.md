# MA3042 · Read descriptor identity and bytes from the same open file

The current readSnapshotFrameStat takes os.Stat(path), then opens and
fstats the file again through readBoundedFile. Internal writers are fenced
by snapshotMu, but the return tuple is formed from two path resolutions.
Test capturing both frame bytes and identity from the same descriptor,
using the existing bounded read loop, not changing the fit check or the
legacy/paged reader. Check same-file identity including replacement,
directory/not-found/refusal behavior, and actual signed open/describe.
Check path and descriptor stat calls from source, and time signed opens
independently of MA3041. This machine restricts ptrace; do not report
measured syscall counts unless an actual trace is available.
