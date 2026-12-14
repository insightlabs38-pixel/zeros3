# MA2961 · Reuse per-call write scratch across groups

A row at a time is copied into index maps and the active group's
owned entry slice. The write consumes its byte slice synchronously;
between groups neither temporary array needs to escape. Keep one
capped reusable byte/entry slice per append call, isolated to
multiple groups. No reuse across calls, no format or sync change.
Vary one-group and many-group workloads; independently compare
retained-vector and exact two-pass paths. Verify reports, the
post-reopen state and signed ranges, and compare with no reuse
using the same compiled binary. This does not yet qualify an
ordinary publication-path change or assume the same benefit there.
