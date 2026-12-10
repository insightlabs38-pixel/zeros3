# MA1136 ordinary checkpoint

The standalone sparse diff now passes 144 signed packed reads, dense 48-ref and sparse 128/640-ref table checks, above-4-GiB location arithmetic, deep Verify, and regenerated producer identity. It reapplies exactly at zero fuzz.

The new scratch graph transition test seeds prior C/O/P fingerprints, switches to the trusted regenerated ones, and tests identical canonical plans against cache-off. In this fixture the first pass under new keys misses 18 options while reusing 8 shortlist entries; the next pass hits all 18 options without changing the graph. This is evidence of bounded cold rewarming in the fixture, not an estimate of an upgrade's cost on a production store. Race remains in progress, and the compound variant is separate.
