# MA2629: use the publication token on native point writes

If MA2626 qualifies the directory restore proof, apply the
same negotiated stable-store publication sequence to native
standalone sync and replicate. A concurrent writer restoring
a historical revision retains current data even when it has
the exact original ETag and manifest. Legacy and ordinary
S3 conditions are unchanged. This is a separate point-write
test of the exact same sequence identity; it does not claim
to cover an initially absent-key retry.

Seven focused and seven race checks passed. Both point paths
observed sequence 2 at planning, then refused a restore
at sequence 4; sequence 4 and the restored bytes remained
current. Include the MA2624 point add-on and then the MA2626
sequence generator before this patch. This patch does not
change normal public S3 ETag preconditions or the handling
of initially absent objects.
