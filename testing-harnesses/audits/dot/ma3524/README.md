# MA3524: exact wide-only multipart delete lock release
On 32,768+ active uploads, let namespace readers continue during
the existing read-only membership scan. Retain commitMu throughout
and reacquire Store.mu before returning or journaling. Small scans
are unchanged. No new count, cache, disk or wire format.
Live membership create/abort/complete holds both locks; journal
and checkpoint loading precede Store publication. A published
upload's bucket is immutable. This invariant is documented.

Nine ordinary and eight runtime race groups, both Linux builds
and exact forward/inverse. Signed refusal at the threshold,
negative below and at the threshold, four competing real
create/delete outcomes per lane and unrelated upload persistence
across reopen were all exact. Existing live conflicts and replay
witnesses passed. MA3518/MA3522 price the controlled fairness
effects. The lazy count trials are alternatives, not part of this
patch. No implication that wide scans or DELETE work disappear.
