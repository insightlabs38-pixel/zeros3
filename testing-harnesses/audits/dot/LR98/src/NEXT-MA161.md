# MA161: retain one exact bucket key per contiguous proof run

Follow MA159/160 on V4 startup, but focus on structural row
accounting rather than I/O. Current fused checkPageRows159
increments a string-keyed map for every object row, although the
validated page keys are ordered and same-bucket rows are contiguous.
Test exact last-key reuse (do not retain aliases into mutable page
or key scratch), and separately batch increments per run. Compare
against both the current fused and older split validator; varying
many tiny buckets, the single large bucket, and history-only pages,
with whole actual SharedOpen and native integrity/recovery.
Preserve the current unknown-bucket and count handling,
scheduler/format, page order checks, and journal/body/page error
precedence. No trust-policy changes.
