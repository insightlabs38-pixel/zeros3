# MA162 qualification

Twenty-one native top-level tests passed (including signed LIST response,
delimiter and cursor, cache non-admission, mixed and golden manifests,
timestamp and recovery controls). All 21 passed again under race (1.800 s).
The historical pre-feature manifest refusal and current reader round-trip
passed after fetching and building the pinned historical binary separately.
The first scratch run lacked its old binary and golden testdata; both
fixtures were supplied for the recorded successful reruns. Exact patch
reapply passed. No full-suite, fresh-disk or remote storage claim.

Signed 73-object, three-page HTTP round trip passed under race (1.063 s). Standalone vet and build passed.
