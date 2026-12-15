# Clean direct JSON for large versions CLI output
Compose MA3614's large-output routing with MA3640's exact
pretty JSON emitter, using the existing snapshot escape
helper. Keep small command behavior and the bounded text
writer. No output schema, ordering, locale or storage
format change. Test actual compiled CLI on persisted
large history, encoding/json byte oracle with invalid UTF-8,
control/HTML/Unicode and deletion tags, ordinary/race,
producer and both Linux architectures. Do not extrapolate
formatting trials to whole-store historical read latency.
