# MA3399: validate a follower response stall on the unmodified owner

Turn LR919's queue geometry into a controlled witness: stage a real
separate leader and two idempotent-style ordered creations.
Pause the later slot before its publication, hold the earlier
caller waiting, and verify that the earlier unit is already
durable and readable through the signed API. Both keys must
then commit exactly once. This uses the unmodified DF104/105
engine and no time-based performance claim. No acknowledgment
change is proposed until bulk submission and later-fault rules
can be tested separately.
