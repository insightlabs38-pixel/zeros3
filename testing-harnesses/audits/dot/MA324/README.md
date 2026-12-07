# MA324: File-local parallel hashing with a bounded copy pool

**Controlled preview, no default.** Hash each block on a worker after
copying its borrowed CDC view into a fixed pool of at most workers+1
chunk buffers. The scanner owns the original view; no second file read
or stale-offset assumption. Worker results are indexed in native order.
The 4-worker extra scratch cap is 1.25 MiB plus the native chunker.

| Warm ext4 32 MiB | Two workers wall / CPU | Four workers wall / CPU | Four worker allocated bytes |
|---|---:|---:|---:|
| Repeated random block | .826 / 1.361 | .694 / 1.330 | 1.40 MB |
| Periodic | 1.192 / 1.561 | .732 / 1.438 | 1.34 MB |
| Go executable bytes | .907 / 1.390 | .817 / 1.412 | 1.40 MB |
| Runtime source bytes | .759 / 1.199 | .739 / 1.319 | 1.37 MB |
| Mixed | 1.050 / 1.257 | .840 / 1.441 | 1.49 MB |

Seven matched rotations against the selected MA321 scanner. All 175
native end-results are byte equivalent by chunk digest/length/offset;
tested small inputs, EOF and local read errors; small-case race passes.
Unlike resident hash-only (LR179), the extra copy and synchronization
raise process CPU 32–44% at four workers. Test transferring ownership of
a sealed slab and copying only unresolved boundary tails before spending
that CPU on the default sync path.
