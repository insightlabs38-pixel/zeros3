# MA2608: rerun shared remote-reader lifetime against final DF88

The owner final stage changes directory sync, authority transfer,
and proofs, not the shared root remote client close. Reapply
the independently qualified MA2575 root lease and preserve a
same-version reader while another handle closes. Preserve exact
later reads, last-handle drain, same-root reopen serialization,
and unrelated-root independence. Not an owner-branch write.

The exact final DF88 control canceled the still-active handle's
read in both repetitions. With the lease, the original gated
read and subsequent signed/full reads were exact. The final
close still drains and a same-root reopen waits for its own
drain, not unrelated roots. Eight focused and four race
groups passed, including the owner's close and restart tests.
The issue is a same-process shared-client lifetime error, not
a data-loss result.
