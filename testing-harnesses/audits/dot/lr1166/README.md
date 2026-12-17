# LR1166: keep the restore inventory acceptance frontier

The pinned client reads and bounds the complete response before
checking status or typed JSON. A transport short read may
therefore be retried even when an early field would look invalid.
An over-bound body is terminal even if internal fields also
look wrong. An apparently valid prefix never establishes a
commit frontier.

This hosted ordinal model exhausts 512 three-attempt combinations
of normal, typed-failure, short body, size bound and retryable
or nonretryable status for a replay-safe request, without
cancellation. Returning an early typed error changed the
observable reason/attempt count in 168 scenarios and acceptance
in 13. Preserving stock read/status precedence matched
the declared reference model. This is not a security or fault
reproduction and not evidence of a current implementation bug.
It records a constraint for future streaming proposals, not a
recommendation to adopt the modeled decoder.

MA4816 takes the lower-risk buffered route: same stock response
reader and body bytes, only typed decoded materialization is
different, with original fallback for error parity. Re-test
real short bodies, malformed final rows, and zero publications
rather than assuming the abstract model proves those effects.
