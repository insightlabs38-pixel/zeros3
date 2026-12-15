# MA3510: actual locked scan cost on empty bucket deletion
The signed native lifecycle matched normal/race: a local upload
prevents deletion before and after reopen, local abort permits
deletion, and an unrelated durable upload remains present.

Twelve ordinary requests per isolated inventory size. Synthetic
foreign registry rows demonstrate scale, not checkpoint behavior.
Median locked scan / full signed request:
- 0: 0.08 us / 113 us.
- 256: 2.95 us / 137 us.
- 4,096: 45.37 us / 165 us.
- 65,536: 956 us / 1,155 us (maximum scan 2.10 ms).

This prices a wide shared-lock bottleneck, not a default need
at typical load. MA3516 tries an on-demand sparse count after a
true wide negative, checks hot/cold costs and durable lifecycle,
and preserves all existing denial conditions.
