# MA4818: clean bounded same-store restore mapping

One fresh stamp 80760c781f90289fb6aeb2cc93f12edd118f67c2 from pristine DF123/124
f6020da0439d4ae0cfb017bd66b943afba88cefd. Share the ordered
batch runner; same-store restore maps only active rows,
while fork still supplies its former eager map. Retain an
unattempted suffix, return the exact fallback start, preserve
retry/unknown outcomes and publication order. No protocol change.

Eight ordinary and eight race groups plus three focused
retire-all. Actual signed fork/restore, concurrent writers,
reply loss, session reads, batch protocol, simulated
publication-cut recovery and reopen, and direct mapping tests
passed. Verified both Linux build artifacts and exact forward
and inverse. The cross outputs used exact regular alternate
paths; no reduction in validation.

The bounded mapping control starts with 64 mapped rows, not
one million, on initial refusal. This is not the full inventory
heap delta or a whole-operation latency measurement.
