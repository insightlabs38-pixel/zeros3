# MA4620: retain the release just acknowledged at capacity

The 4,096-row bounded roster used backup-ID order to evict the oldest
identities. It can remove a newly released older identity immediately,
leaving no durable indication for a retry. This standalone candidate
retains the just-acknowledged ID, then uses existing canonical UTC
release-event time (with ID order for ties) for eviction. The roster
stays ID-sorted and the wire, cap and commit protocol are unchanged.

The cap/tie test and six existing DF119/DF38 groups passed normally
and under race, including release/takeover interruption hooks; both Linux
builds and exact inverse passed. The dedicated signed end-to-end cap
and lost-ack control remains MA4638. Do not claim that lane here.
