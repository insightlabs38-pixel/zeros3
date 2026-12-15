# MA3333: DF99/100 ordered namespace prune plan

Exact standalone engine `c69b5e490d8e6600b9af997ebe2369f561b41420`.
Bucket/prefix listing now uses the already ordered immutable
namespace view, retaining groups only when a version is
selected. The single-key path and existing option validation
are unchanged. The snapshot is released before emitting
the already-counted plan.

Nine focused normal/race groups passed, including exact
prefix order after reopen, deleted-bucket history, crash cuts,
batched apply and snapshot survival. Exact inverse, producer
identity and both Linux builds passed. Timing is in the older
[3,072-key test](../ma3332/README.md). For DF103, the separately
tested [MA3362](../ma3362/PLAN.md) also avoids materializing
protected base-table rows; do not stack two prefix planners.
