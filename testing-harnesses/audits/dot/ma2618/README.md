# MA2618: compare native point-sync ETag and version semantics

The validated MA2601 correction is specific to native directory
commit recovery. Test whether standalone sync/replicate gives a
different outcome for a concurrent metadata-only write whose
body and ETag remain the same versus an actual body change.
Use normal signed tool operations on owned application fixtures.
Record exact current bytes/metadata and version count. This
does not redefine ordinary S3 ETag/If-Match semantics; a later
native precondition strengthening would be an explicit choice.

Both normal cases passed. A different-body intervening
write rejected the following commit and kept its metadata
current (two versions). A metadata-only intervening write
kept the old body ETag, so both stock sync and replicate
accepted the later request, replacing current metadata and
leaving three versions. The prior write is still in history.
No patch is selected on this baseline observation alone.
