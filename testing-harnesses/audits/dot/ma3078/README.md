# MA3078 · Namespace shard imbalance confirmed; broad mapping held

The current shard function puts the first 16 adjacent pages of the
fixture generation into four shards. With 1 MiB divided over 16
shards, nominal room for the working set did not mean it fit into
those four. Three alternative placements each reduced hot-only misses
475→16 on both native CMake/curl page layouts, with 432,930 exact
checked page responses across all lanes and identical stock/A/A reads.

There is no universal replacement. On the curl stride-17 fixture,
all alternatives increased total read bytes by 44–124%; some improved
foreground misses while still increasing total bytes. Several 4 MiB
cases were flat or mixed. Geometry confirms that the simple
multiply-high placement can alias regular strides even while it
spreads consecutive pages. No production change.

Retain the measured 1 MiB imbalance and test fewer shards at small
explicit budgets, keeping the current default and assessing both
capacity utilization and lock contention before any change.
