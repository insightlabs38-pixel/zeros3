# MA2829: an empty retirement dirties the clean locator

On a real one-pack store, both the empty-carry case and a candidate
canceled before swap reproduced the problem. The owner installed an
all-zero but allocated retirement bitmap, despite hiding no physical
pack. The existing locator-generation writer then rejected the state
as not clean. The guard preserved the same snapshot and that writer
accepted it in both cases.

All six signed range checks and deep checks passed across owner,
candidate and candidate-race runs. Pack file membership stayed
unchanged. Four existing controls passed normally and under race,
covering actual retirement, a republished target, old readers, and
concurrent work during maintenance.

This is a reproducible state invariant, not a claim that all maintenance
passes are affected or that the change speeds every reload. Keep the
independent [MA2831 guard](../ma2831/PLAN.md) separate from the ordinal
search work. [Stock](raw/stock.log.gz) · [candidate](raw/candidate.log.gz)
· [race](raw/race.log.gz).
