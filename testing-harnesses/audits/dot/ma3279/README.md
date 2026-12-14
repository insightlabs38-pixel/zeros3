# MA3279: Flat proof graph savings are smaller inside real proofs

Run the exact [MA3276](../ma3276/README.md) engine against stock
on 4,096 genuine tiny pins and a separate stored migrated delta
history. Fresh store per timed invocation; five counterbalanced
A/B/A rounds, 30 exact full-proof receipts with identical roster
digests and no issues. Fixture setup is outside timing.

The flat patch allocated 25.80–25.81 MB versus 26.53–26.80 MB
for the first stock arm, a 3.7% median paired reduction and a win
in all five pairs. Duplicate stock varied around allocation
parity. Full delta-phase allocation was mixed and time did not
separate from stock variation in either workload. In one flat
round stock duplicate and candidate both had large wall-time
excursions. The much larger isolated planner reduction is real,
but it does not translate into a similar whole-proof improvement.

This measures the native deep body phase, not the entire verify
command, process peak memory, media I/O or production latency.
Both bodies and proof validation remained unchanged.
