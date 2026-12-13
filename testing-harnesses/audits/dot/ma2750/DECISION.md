# Does seal overhead cause nonconverging all-live compaction?

The existing denominator includes seal/index bytes; the numerator
is deciding frame bytes. A failed 512-byte no-op control in MA2746
actually rewrote 255 groups with no dead records. Test ordinary
small records at multiple sizes, including the default 1 MiB target,
through three repeated real compactions and byte-exact reopen.

Candidate is intentionally narrower than replacing the utilization
formula. A sealed group is excluded only if proved full under this
target, every physical data frame still decides its bytes, and it
contains no tomb. Any stale/tomb/underfilled/damaged group stays on
the incumbent path; in particular growth re-merges old underfilled
groups. Recompute counters at reopen. Require all current and retired
records exact, both arms retain useful compaction and the guard
causes zero writes on full live positive controls. Skipping
unnecessary compaction is not a replacement for explicit verification.
