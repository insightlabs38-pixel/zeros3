# LR774: move bounded journal validation out of the writer

On real v1 and J2 journals, compare two controls that
validate the entire committed suffix at the serial write
check against an exact advance outside the writer followed
by one new unrelated frame or a current-cut zero-read
control. Measure logical bytes and time
strictly inside the writer precondition. All lanes must
commit the same intended value for independent keys.

The optimistic advance still has to pay for the off-lock
proof, and the serial path need not represent grouped
native throughput. A smaller writer window is not a
claim about signed end-to-end latency or request rates.

All 56 focused and 56 race lanes passed. In the focused
pairs, v1 reads inside the check fell from ~88.5–88.7 KB
to 112 B (median 166–282 to 1.9 µs), and J2 from
~364–365 KB to 572 B (1.29–1.32 ms to 7.7 µs).
The current-cut arms read zero bytes. Full pre-validation
still ran before those shortened checks and moved that cost,
rather than eliminating it.
