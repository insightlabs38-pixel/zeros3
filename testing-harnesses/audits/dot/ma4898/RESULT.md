# MA4898: unchanged replication window liveness

An unchanged signed window of 15 wide objects in two real ext4
stores. The original full validation and object identity tests still
run before the experimental branch. The completed window was kept
live across a forced GC, then consumed through the native reporting
wrapper; all stats matched exactly. Mixed unchanged/changed planning
also matched commits, transfer needs and errors.

Live is the process HeapAlloc delta after GC while the plan is still
live, not peak heap, RSS, or total-allocation reduction. Measurements
include both loopback servers and client. CPU and wall cover planning
only. Two duplicate controls and five rotated rounds per lane.

| Lane | Arm | Live delta MB | Total allocated MB | Process CPU ms | Wall ms | Live wins vs both |
|---|---|---:|---:|---:|---:|---:|
| focus | descriptor controls | 4.199 | 144.589 | 160.406 | 104.438 | controls |
| focus | aggregate | 0.009 | 144.556 | 158.985 | 101.572 | 5/5 |
| race | descriptor controls | 4.203 | 157.029 | 4463.992 | 2806.123 | controls |
| race | aggregate | 0.009 | 158.606 | 4526.538 | 2779.195 | 5/5 |

Select the aggregate summary for a clean stage: exact successful and
unchanged counts, byte/chunk accounting, no transfer on identical keys,
and unchanged mixed planning. This removes a live reference after
validation; it does not avoid network bytes or parsing allocations.
