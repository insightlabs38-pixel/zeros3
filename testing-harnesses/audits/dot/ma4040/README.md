# MA4040: qualified single-stamp projection bundle

Pristine DF110/111 plus MA3992 sparse/hint changes and MA4010
typed journal decoding, composed before one producer stamp.
Groups were not stacked from previously stamped patches.
The originals remain available as independent artifacts.

Two signed mirror-discovery fixtures exercised a real overwrite,
deletion and unrelated change, followed by sparse-to-dense growth.
Grouped J2 and compact2 both reused the same warm cache entry;
their cursors advanced 98 → 101 → 165 and exact planned puts
and removals stayed in scope. Tests discovered removals but never
sent a deletion outside the in-process fixtures.

Four ordinary groups, three race groups, Linux amd64/arm64 and
exact patch inverse passed. No wire change, no combined p95 claim,
and no integration into another branch.
