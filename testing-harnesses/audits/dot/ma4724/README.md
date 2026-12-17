# MA4724 complete: verified per-worker scratch for signed namespace batches

Standalone patch on DF121/122 owner `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`.
A worker borrows a serving FD holder and uses its record/decoder scratch.
Each payload is consumed before the next read. Packed CAS verification,
loose/virtual fallback, whole SHA and MD5/ETag, and commit order are
unchanged. [MA4722](../ma4722/README.md) isolates repeated-open savings
from the roughly 89% reduction in fresh-batch allocations.

The clean patch matched signed readback from a real alternating
compressed/raw pack, plus fork, snapshot, lost-reply and remote proof
controls: 15 groups ordinary and race, and two retire-all groups.
Both Linux builds and exact inverse checks passed. The first arm64
artifact copy ran out of disk; retry reused the completed checked
stamp, ordinary, race, retire-all, and amd64 phases.
[MA4728](../ma4728/PLAN.md) independently tests a namespace fork whose
commit actually fetches offloaded data. Do not stack producer stamps.
