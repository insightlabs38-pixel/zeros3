# MA3270: Coalesce raw-piece reads within the existing verification pass

Gate on MA3264's real duplicate-read witness. Scope a single-flight
to the already pass-local verified piece pool, keyed by digest
and expected length. It must keep only correctly read and
digest/length-verified bytes. Share success, not a storage error;
waiting proofs retry a failed piece themselves. Continue full
body SHA-256 reconstruction in every independent context.

Compare exact distinct-body proofs, serial and gated concurrent
storage calls, a failed leader with a recovering follower, and the
existing DF97 healthy/damaged-base comparisons in normal/race.
Leave serving caches, persistent formats, piece budgets and
cross-pass freshness alone. This is an audited trial, not yet a
clean stamp or an end-to-end performance claim.
