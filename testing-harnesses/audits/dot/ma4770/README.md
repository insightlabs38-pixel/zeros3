# MA4770 complete: one payload hash per replay sequence

Test-only DF123/124 derivative with local validating RoundTripper
and shortened, artificial retry delay. All attempts rebuild the
request/signature; the receiver verifies SigV4 and the expected
payload digest. Each 8 MiB, 64 KiB and empty fixture has a one-503
and a no-fault control, on the streamed and buffered paths.
Attempt counts, exact reply and body close ownership passed in
ordinary and race. No extra retries or immutable-body changes.

Six 8 MiB calls with one retry each hash 96 MiB stock and 48 MiB
memoized. Ordinary buffered time 67.4/74.5→34.4 ms (5/6 rounds
beat both controls); streamed 71.7/68.5→35.9 ms (6/6). Race
confirmed reductions on both paths (6/6). No-fault hashing is
unchanged and timing is not reliably improved. The shortened
local retry delay deliberately exposes hashing, not WAN latency,
provider throughput or actual failure frequency.

[MA4778](../ma4778/PLAN.md) is the separate clean candidate,
with no process-global toggle or benchmark counters.
