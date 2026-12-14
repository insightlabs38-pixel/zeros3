# MA3133 · Hold a tight scrub-repair donor-cache cap

The test-only donor cache retains data only for digests named more
than once by already bound repair requests and applies a byte cap.
It does not trust a report in place of authoritative index checks
or verify less of a repaired pack.

Both normal and race passed 192 modeled donor uses plus the existing
signed peer repair, publication cut, narrow scrub and DEFLATE recode.
In the disjoint model the candidate held zero donor bytes instead of
16 MiB, with the same 64 loads. With a fitting 16 MiB cap, repeated
and mixed lanes made exactly the incumbent's donor calls. At 1 MiB,
mixed rose from 32 to 60 calls and repeated from 8 to 36.

Do not make the cap a default. These are donor-retention charges
and loader counts from the model; the native tests qualify bytes
and failure behavior, not a real-world memory or wire saving.
MA3143 checks a separate no-forced-eviction lifetime policy.
