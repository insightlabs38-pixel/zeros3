# MA3255: DF96 background hits still change serving policy without fills

Use the exact unedited DF95/96 owner. Admit two verified 4 KiB
chunks into one deliberately small cache shard with signed GETs.
In one arm, call the optimizer's ordinary background whole-body
materializer on A. Then use actual signed GETs to admit C.

Without background work, A is evicted and the next signed read of
B hits. One background read of A admits nothing but sets its
CLOCK ref bit, so B is evicted instead and the next signed B read
has one additional miss. All bodies matched exact bytes.

Separately, 4,096 exact background reads admitted zero entries
while loosening the serving admission-throttle exponent from 4
to 3. Normal and race observations matched for both witnesses.
This is a small, same-shard mechanism witness, not a prediction
for the default working set or a guarantee that background
recency is always harmful.

[MA3257](../ma3257/PLAN.md) tests the two policy signals separately;
preserve the reported aggregate hits DF96 expects, foreground
behavior, and the existing verification-age rules in every arm.
No changes to serving code or defaults in this audit witness.
