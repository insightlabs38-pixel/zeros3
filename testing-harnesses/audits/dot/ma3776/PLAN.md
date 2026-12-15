# MA3776: qualify in-place root FIFO filtering with a shrink guard

MA3760 showed the corrected in-place filter can retain the working
backing under quiet churn without repeatedly growing and discarding it.
Compose it with the already-qualified ticket identity check at the
exact DF106/107 owner. A large visible backing contracts independently
of stale-ticket count; otherwise filter in place and clear the unused
tail. No hidden-prefix claim, map shrink, new admission policy,
persistent change or additional entry fields.

Qualify exact ordinary/race current-incarnation and signed durable
replacement, wide-to-small bounds and a synchronized reader/writer
check under pressure. Keep forward/reverse, producer stamp and both
Linux builds. This is an alternative whole artifact, not a patch to
stack on MA3752's prior stamp.
