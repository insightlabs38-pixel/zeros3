# MA4690 complete: equal initial encoding in native reply retention

The two arms now both serialize every initial reply at the same point.
Allocation for initial sends and fixture setup was similar across all
seven shapes; the encoded arm's reduction in retained heap therefore
does not depend on skipping the initial encode in either control.

At 256 runs of 512 successes, retained heap fell 18.93→12.58 MB.
Mixed replies fell 19.28–19.33→12.58 MB; mostly skipped fell
12.78–12.81→2.62 MB. At 32 successes/run: 1.18→0.79 MB. At one
error/run the encoded shape still retained more (49 KB versus 45–46 KB).
The cached buffer required no extra allocation in in-memory replay.
This is a Go fixture with the current DTOs, not a live server, network
timing or proof of exact retry behavior. A guarded wide-reply variant
may be worth a signed holdout. Keep narrow replies and retry policy
unchanged until that independent evidence.
