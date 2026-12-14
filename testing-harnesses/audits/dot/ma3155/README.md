# MA3155 — actual donor lifetimes in signed multi-pack repair

Exact DF95/96 owner with the MA3143 last-use policy and independent
compiled stock. Sixteen damaged owned packs: twelve distinct donors
and four physical records needing one shared donor. The signed loopback
peer delivered 13 records and 519,168 payload bytes in both arms. Every
pack regained its exact original physical bytes and reopened cleanly.
A repeat did not request another payload.

Observed retained donor slice capacity peaked at 573,440 B in stock and
49,152 B in the trial (−91.4%), in normal and race. These are actual
cache bytes in the tested repair, not process RSS. Existing signed
targeted repair, recode, publication-cut and scrub controls passed.
No forced cache eviction and no throughput or WAN claim. MA3162 is
the separate clean stamp and Linux build qualification.
