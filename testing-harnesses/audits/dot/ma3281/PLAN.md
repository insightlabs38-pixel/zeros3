# MA3281: Single pending page needs no ready-channel relay

Every grouped hedge caller currently starts a relay goroutine and
makes two channels even when only one page is pending and its
immutable ready channel already represents the same event. Test
using that channel directly for one page; keep the original relay
for more than one. Retries, byte limits and cache ownership do not
change. Compare with identical-stock lanes on the no-network denial
path, an empty control and multi-page control; run the real first-
arrival, alternate failure, owner-wins, shutdown and disjoint cases.
