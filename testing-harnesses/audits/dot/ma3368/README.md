# MA3368: protected point history on exact DF103

Standalone engine `f027543add48e31dc7c37fa2ef499bc95014256d`.
The pruning point lookup shares the normal overlay/frozen/table
lookup. A protected base row uses the existing checked count;
gap, selected rows, or doubtful evidence use old decoding.
Ordinary history callers still receive the same decoded rows
and damage handling. There is no format or retention change.

Nine focused normal/race groups passed, including a 512-version
protected published key, a real selected version, retained and
current data, exact absence and tombstone precedence, snapshot
survival and checkpoint cuts. Exact forward/reverse, producer
stamp and both Linux builds passed.

[MA3365](../ma3365/README.md) priced the lab path. MA3368 includes
MA3362's broad planner and replaces it if both point and broad
planning are desired; do not stack their stamps. MA3371 tests
that planner together with the independently approved writer.
