# MA2996 · Count exact query memberships without a global pair sort

Many roots can share many digests of one queried object. Audit
the allocation and CPU needed to materialize and sort every
digest/root pair. Count the first verified membership directly;
retain an existing hit-list ordinal per matching root identity.
For an identity encountered again, exact union still applies:
consult its original sorted list and record only novel additions.

Test wide duplicate-body objects over real packed storage and
snapshots with clustered and fragmented layouts, plus rare and
single-digest controls. Require exact signed and independent
damage, multipart and concurrent oracles. Include an explicit
cross-row identity duplicate test; do not assume constructed
root identity strings are collision-free. Keep the scheduling
guard separate and unchanged. Compare alternating A/B/A on the
same reopened image, not different physical stores.
