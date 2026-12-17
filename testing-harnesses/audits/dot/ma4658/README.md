# MA4658: ordered interrupted-restore cleanup membership

An actual scratch tree and strict, authenticated native inventory
contain 8,261 desired names. Both candidate and stock make the same
387 removal/SkipDir decisions, including missing desired files,
exceptional extra names, an unnamed parent, and the progress
checkpoint. The probe removes nothing; normal and race are exact.

Both arms own identical path content. Ordinary allocation to build
membership fell 1,005,168→617,432 B (race 1,005,728→617,992 B). The
ordinary complete walk was essentially unchanged at about 5.55 ms;
traversal allocations were approximately flat. This is primarily a
membership-build allocation improvement, not a restore latency claim.

[MA4672](../ma4672/PLAN.md) stages the separate authenticated real
restore/restart integration, retaining proof and checkpoint rules.
