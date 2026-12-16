# MA4262: keep existing repeat promotion

Reject a broad rule that skips whole-record promotion whenever the
shared admission shard is too small. This is separate from MA4248,
which removes an impossible cache-admission allocation without
changing promotion or backing reads.

In the 1 MiB CDC lane, the first signed range was identical (13,094
stored bytes), but stock then read zero stored bytes for all five
repeats despite zero shared residency. Suppressing promotion reread
11,645 bytes on **each** repeat (58,225 extra). That demonstrates a
reuse path not captured by shared-admission counters. At 32 MiB both
CDC arms retained 109,983 bytes and reused them. The authority
arms matched at both budgets. Both independent lanes reproduce under
race; exact signed bytes and B5 follow-up controls passed.

The 48 observations per lane are physical packed-source counters,
not device traffic or timing. Do not promote this candidate. Preserve
the generator and signed reproducer rather than a production patch.
