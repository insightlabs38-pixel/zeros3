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
