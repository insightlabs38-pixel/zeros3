# MA3138 · Fix the accounting in isolation; hold the memory policy

The stock second-pass counter charges a predicted base group even
after discarding it. Reserve-on-admit corrected this in the unit
case and accepted more useful compact bytes under controlled tight
budgets. Full optimizer graphs stayed exact in three cap pairs in
normal and race runs. Concurrent reservation conserved its budget;
native planner observation was two-worker, not an order proof.

At 4 KiB, native compact admissions rose from 2,528 to 4,032 B, but
raw zero-locality descriptor charges rose from 8,176 to 16,296 B.
The race run also had a different stock scheduling outcome
(2,080 B compact), while the same membership/plan checks held.
At the existing 32 MiB cap both arms admitted 123,104 B compact and
reported equal raw charges, with no refusal in this fixture.

Do not ship a compact-only budget fix in isolation. It can admit
unpriced raw neighbors and is not a total program-memory bound.
A useful follow-up needs a separate zero-locality charge and a cold
workload where the normal cap actually binds. DF96's official
107 MB npm holdout measured large raw warm-block retention, not
evidence by itself that second-pass compact admission saturates.
