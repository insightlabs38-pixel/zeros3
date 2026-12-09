# MA706: simultaneous deletes do not share the single reserve release

Closed DF60, signed requests against an owned server. Force two first journal appends to fail with injected ENOSPC until the real 2 MiB final reserve is removed. A diagnostic barrier guarantees both handlers enter recovery after their failed writes. Two exact repeats returned one 204 and one 507. The successful key was gone, the rejected key and unrelated payload remained, and the reserve had been released. Neither a real filled filesystem nor a power-loss test.

The existing retry is tied to the request that removed the reserve. This is a distinct liveness limitation, not evidence of a bad acknowledgment or data loss. Do not change it by blindly retrying every ENOSPC. A bounded shared release outcome would need tests for unrelated, repeated and concurrent failures.
