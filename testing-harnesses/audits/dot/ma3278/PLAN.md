# MA3278: Detach ordered multipart roots without copying whole sessions

MA3273 keeps the large sparse win above MA3268, but dense growth
adds allocation and copy work. Test a private standalone mark
arena of bucket/key/upload ID plus a span of immutable part
pointers and their original numeric map keys. Capture the maps
under Store.mu; do sorting, SHA validation and callbacks outside.
Empty sessions aren't retained by this view. Epoch mark, Stats,
LIST, restore, expiry and the journal keep their original paths.

Compare the whole scan against byte-identical compact-run benchmark
controls, with empty/mixed/dense inputs and true physical expiry
reclaim. Compare exact observed multipart part order including
malformed diagnostic text from the owner. A timing result under a
quiet method replay is not a writer-tail claim; require a real
mixed writer holdout before selecting the policy.
