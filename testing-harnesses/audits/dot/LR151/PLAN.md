# LR151 frozen checkpoint and suffix study

Base is MA229 and the MA232 append prototype. Goal: bind an immutable
verified locator checkpoint to a chain position so replay does not
scan all historical records. No retirement of old prefix files in
this first proof; production publication needs its own durable pointer
protocol. Three histories: monotonic add, stable-cardinality churn, and
larger churn. Compare actual reads and matched reopened maps: full
index, full commit-prefix replay, and checkpoint interval 8 / 32 / 128
plus a duplicate full index. Report logical future write work separately
from this fixture's synced bytes and read time. No kernel/device-write
claims. Verify that any wrong base/cursor/suffix fails closed.
