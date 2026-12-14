# MA3219: Avoid idle multipart expiry roster scans

The scheduled idle gate scans the full upload map at each tick when no
part is eligible. Check a runner-local memo of the earliest matching
initiation, keyed to exact owner journal sequence/offset and rule under
the store's publication locks. Recompute the current UTC cutoff on
every call, including pauses, clock reversal and midnight crossings.
The existing real expiration path remains unchanged. Qualify no-match
and younger scans, distinct prefix/bucket, actual durable create/abort,
same-key distinct IDs, boundary and reuse after journal refresh. Compare
against uncached eligibility under sparse/no-match large controls; no
new default until measured.
