# MA2910 · Native low-rate reclaim floor saves copying, not disk space

On truly written 24,000-record ext4 fixtures, twelve epochs of
120 real authority updates each, the 32 KiB record-only floor cut
active copied bytes 87.9% spread, 75.6% stable-hot, and 83.8%
rotating-hot versus the qualified spotless guard. It also avoided
a roughly 1 MB idle copy in the spread and stable controls.
After ordinary retirement, ext4 allocations were one 4 KiB
block larger in all three 32 KiB traces, and 1,143 tombs remained
in every policy. 216,000 live/retired authority decisions and
432 signed objects were exact after reopen.

These are low churn per pass: 120 updates cannot create 32 KiB
of dead 96-byte frames before several rounds. This intentionally
stresses de minimis reclaim and is not a universal WAF estimate,
or a reason to change the threshold by default. The
[deadline/heavier-rate holdout](../ma2920/PLAN.md) tests that
distinction. Reproduce via `bash ma2910/run.sh`.
