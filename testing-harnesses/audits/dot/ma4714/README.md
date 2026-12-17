# MA4714 complete: signed fresh-fork profile points at payload reads

Stock DF121/122, 48 fresh signed batches, 6,144 object publications,
one request per batch, and six exact signed GET checks. CPU profiling
covered the fresh phase, not fixture construction or post-checks.
The allocation differential was sampled before/after that phase.

- Packed record reads accounted for about **95%** of sampled allocation
  space (1,236 of 1,299 MB). The namespace verifier was 94.8% of
  cumulative sampled CPU.
- SHA-256 and the required S3-compatible MD5 each contributed about
  36% of sampled CPU. Kernel syscalls contributed about 13%.
- The signed descriptor variants removed work outside this dominant
  path, consistent with their fail-to-improve fresh-fork results.
  No claim about production traffic, device I/O, or benchmark p95.

[MA4718](../ma4718/PLAN.md) tests existing per-worker packed scratch
without dropping CAS, whole-object SHA or ETag checks, and keeps
separate ordinary/race receipts. This is a profile, not a fix.
