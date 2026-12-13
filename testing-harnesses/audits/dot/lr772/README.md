# LR772: check the final journal suffix at the actual writer

Bind a test-only proof to one local Store instance, bucket
and key after validating the earlier suffix outside the
writer. Feed only its newer suffix into the existing serial
commit precondition. Test that an unrelated intervening
write still permits exactly one publication, that an
intervening create/delete/prune prevents resurrection, and
that excess tail bytes and reopening the same store directory produce
unknown without writing the namespace.

This does not implement or recommend any remote retry token.
It uses a small local serial writer test path in both v1
and J2 journal layouts, not the native batched writer path. It still needs real epoch fencing,
a bounded read/lock budget, compaction and authenticated
response semantics before production adoption. Rejected
preconditions may still have prepared harmless unreferenced
CAS/manifest data, as in other commit paths.

All eight v1/J2 controls passed focused and race. The
unrelated write permitted exactly one new journal row;
a late creation/deletion passed a new mark but still refused
the stale publication with no new row. Over-budget inputs
and actual close/reopen of the same store both reported
unknown; numeric offsets and sequences alone were unchanged
on reopen. J2's 12 disjoint records occupied 5,448 bytes here,
compared with 1,284 bytes in v1, reinforcing a byte cap rather
than an assumption about record count.
