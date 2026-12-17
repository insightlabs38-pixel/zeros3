# MA5008 candidate: delay the protected-root row array until a real mismatch

MA5002 coalesces identical runs only after parsing every root into its own
array. The next experiment compares streamed ID+Size rows against one
previous fully bound, immutable root per object kind: retain exact prefix
by reference until the first mismatch, then copy the verified prefix and
materialize the rest. A shorter equal prefix is not a full duplicate; a
later corrupt or differently bound manifest still returns no protected
set. Never reuse the previous manifest's hash, header, object authorization
or validation. Do not accept or commit any decoder result before
loadRootWith has validated all existing repository/backup/inventory binds.

Screen identical, near-prefix, trailing extension, shorter root, legacy
separate kinds and disjoint backup shapes. Count held and copied rows,
check earliest-root Size precedence, maintain exact old errors on invalid
or missing root, and include signed independent restore and collection
after a changed generation. Hold any policy until the narrower MA5002
qualified patch is closed; no independent producer stamp stacking.
