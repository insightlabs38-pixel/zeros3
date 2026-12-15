# MA3402: separate a baseline timing-sensitive check from MA3394

The narrow guard's direct defensive test passed. Its first focused
run failed the unmodified DF104 bounded-suffix assertion by 31 B
when writes ended as a checkpoint finished. Preserve that result.
Without the guard or any added test hooks, repeat the exact
bounded-suffix subtest on the attested DF104/105 owner with one
and two Go workers. Only a matching missed-scheduling-bound
assertion is a comparable outcome; all other failures are
unclassified. A stock miss would not qualify MA3394, but would
show this validation gap is not unique to it.

## Baseline result
Unmodified DF104/105: one worker passed all 24 repeats; two
workers missed the same bounded-suffix assertion in 3 of 24
repeats (18,401–28,586 B in those attempts). All failures used
the existing scheduling guard, not a new patch or file fault.
This independently shows the observed MA3394 gate failure is
not unique to the defensive change, and makes no rate claim
outside this controlled floor and host. Do not remove the
assertion or relabel the held MA3394 as qualified.
