# Find the signed bucket-list lock crossover
MA3494 fixed-work normal control found a wide 4,096-bucket fairness
benefit, but no consistent priority gain at 64. Measure 256, 1,024
and 2,048 durably populated buckets before considering a large-roster
only change. Eight fully position-balanced trials per size, each
with two independent stock arms and separate detached reflective
and typed candidates. Same work and response checks as MA3494.
Treat full-batch completion, LIST, HEAD and PUT latency separately.
A threshold requires repeatable point/write benefit without changing
a small roster; typed sort must earn its own complexity.
