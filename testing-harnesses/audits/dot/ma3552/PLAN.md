# Clean bounded age priority: preserve idle probes and release discarded pointers
The native prototype showed physical reclaim on both real release
traces, but source review found two important guard details. The
maintenance scheduler also uses an eligibility limit of one; leave
that existence probe on the original early-stop path. Clear all
unselected upload pointers and clamp the returned slice so their
retained part graphs do not survive for the rest of a batch.

Consider ranking only for the real 128-session expiry selection
and at most 4,096 total active uploads. Sort immutable snapshots
only after unlocking. Test one-row allocation guard, deterministic
tail ownership, real durable oldest capping and signed interval
boundary after reopen plus the existing fault/scope witness.
No new cache, frame format, or grouped-abort patch stacked.
