# MA2631: interaction of final directory source bounds

Bring the already qualified expected+1 scan bound and descriptor
state correction from MA2598 onto the updated final DF88 engine
that also checks replacement identity (MA2627). Keeping scan,
upload, fallback and final mutation checks coherent matters:
each file is seeded with a bounded, pinned plan, and an
unavailable/replaced source must not clear an unrelated holder.
Exercise real signed mutation, partial failure, duplicate
chunks and hold-time controls. This add-on does not select
any alternative holder representation or wire protocol.

On MA2627, seven focused and seven race checks passed.
The standalone additive patch leaves both source replacement
and local file sizing checks in place.
