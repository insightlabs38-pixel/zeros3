# MA4780 complete: persistent discovery throttle can fall back to full PUT

Ten local signed DF123/124 cases normally and under race, with
an existing destination. After 3 discovery replies of 429 or
503, stock reaches the general capability fallback: one full
1 MiB PutObject. The narrow experiment returns the busy result
without that PUT and keeps the prior bytes and history exact.

A real 404 fixture still falls back in either arm, and a single
transient 429/503 recovers natively in both arms without a full
PUT. Attempt counts and destination outcomes matched across
test modes. The busy-vs-incompatible distinction is a proposed
policy, not a selected default: a foreign endpoint can reject
discovery temporarily but still accept an ordinary object PUT.
No claim that the candidate works for those installations.
[Recovery record](RECOVERY.md) explains why no passed lane was rerun.
