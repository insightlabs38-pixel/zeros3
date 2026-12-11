# MA1433: no prior usage snapshot at the changed graph mark

The duplicate fixture had a **graph-delta** mark but zero **usage-delta** passes. The explicit fallback diagnostic observed the latter's missing prior usage snapshot. The fixture still verified deeply. This validates the distinction between the two mechanisms, not the duplicate invalidator.

A source rebuild installs the graph but returns its full scan; an additional unchanged graph mark is needed to seed the count cache. The original follow-up deliberately changed roots before that prime. MA1434 primes it first and will test the actual incremental transition, separately from MA1430's first-prune scope.

[MA1434](../MA1434/RESULT.md) subsequently primed usage first and obtained the real incremental witness, including the nonprimary duplicate case. The cold/rebuild limitation documented here still holds.
