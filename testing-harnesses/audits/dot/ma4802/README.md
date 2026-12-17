# MA4802: inspected cleanup timing, keep policy unchanged

All six actual signed cases passed in each ordinary/race lane.
Healthy cleanup released the real decoded index under both arms.
A reply delayed after the peer applied the DELETE waited about
221 ms stock and 66 ms under the test-only 65 ms budget, with
the same released index; one request was sent in every case.
When the request was instead canceled before dispatch, the
candidate returned in about 66 ms and **retained** the real
session at the peer. Existing lazy idle pruning cleared it
when tested at the expiry boundary. No change to the persisted
snapshot or its descriptor. These are deliberately injected
local delays, not WAN, full restore, or global timeout data.

Hold a production default because the table has only four
session slots and a byte cap, and cleanup may not be applied
before the caller returns. Do not weaken the restore witness,
convert the close to fire-and-forget, or promise eager expiry.
This harness is the first new stage using relocation-stable
keys, while still binding the pinned source and actual Go
executable. The first 507 seed attempt was not counted.
