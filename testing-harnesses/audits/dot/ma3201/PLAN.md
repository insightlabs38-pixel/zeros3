# MA3201 · Lost packed cache must not make advisory hints authoritative

On the exact MA3200 read-only prototype, check the lifecycle case
where the presence index survives but the reader is unavailable.
The hint may suppress speculative programs, but actual frame reads
must miss and regenerate every needed option correctly. Start
from real checked cold/warm graph inputs; close only the disposable
packed reader while its in-memory index remains, with no loose
fallback copies available. Compare all regenerated graphs to their
warm originals and check the exact live contents. No production
source or cache format change.
