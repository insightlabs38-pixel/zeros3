# MA2565: settle wakes only when an epoch can unblock a waiter

The official remote fill tracker broadcasts when each request ends.
The predicate tests the presence of an active epoch, not its count.
Under lock, only removing an epoch can make a pending waiter ready.
Test stock, duplicate stock and a narrower notification rule,
including concurrent overlapping settle calls, partial completion,
and later work that must not hold an earlier waiter. Preserve
original epoch progression. Count wakes; this extracted method does
not demonstrate faster Verify, different network activity, or a
new cancellation behavior. Native fill qualification is separate.

Three focused repetitions and two race repetitions passed. On
8,192 modeled completions, duplicate stock woke roughly 15k
times before the final event; the candidate never woke early
and both observers left at the same barriers. This is an
extracted method control, not a native I/O or wall-time claim.
