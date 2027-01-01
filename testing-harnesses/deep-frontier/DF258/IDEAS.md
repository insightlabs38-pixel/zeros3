# DF258 ideas (beyond the mission)
- Facts by node digest could travel with an archive or a transfer: they are true wherever the nodes are, and a receiver could check them against the rows lazily.
- Two generations share most nodes, so an aggregate over facts (min, max, counts) of a new generation costs only its changed nodes: aggregates kept by node would make history queries nearly free.
- The regret of a plan is known before it runs. A scheduler could give uncertain plans less memory to begin with, or run their first leaves of two ways side by side.
