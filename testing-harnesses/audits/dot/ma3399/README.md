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

## Verified witness
Ordinary and race passed on the byte-identical DF104/105 engine.
The first follower's object was already signed-readable and its
own unit durable while a later slot remained blocked, but its
completion channel was not signaled. After the controlled gate
opened, both objects were exact and each published once. This
separates real queue behavior from the synthetic LR919 timing
envelope, and makes no wall-time claim. MA3405 isolates an
experimental signal policy for completed submissions only.
