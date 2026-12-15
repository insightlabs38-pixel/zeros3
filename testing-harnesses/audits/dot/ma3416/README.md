# MA3416: qualify smaller authenticated unit retention

MA3412 measured scoped benefits from a reused digest scratch
and keeping only verified tails and frames. Keep the very
same file reads, ordering, validated encoded bytes, error
cases and full HMAC. Independently re-read and authenticate
each real unit, checking its returned frame and tail even
after read windows are reused. Existing shared recovery
controls and both Linux builds apply. This is not authority
to skip physical verification or a whole-open speed claim.

## Verified DF104/105 patch
Six ordinary and five runtime race groups passed. Independently
reread and authenticated 384 real units in both modes; retained
frames and tails matched after window reuse. Existing contradictory,
in-flight, degraded and partial-group shared-open controls
passed. Static producer, exact stamps/inverse and both Linux
builds passed. This leaves physical reads and full HMAC unchanged.
MA3412 measured isolated allocation; MA3418 is the separate
whole-reopen holdout.
