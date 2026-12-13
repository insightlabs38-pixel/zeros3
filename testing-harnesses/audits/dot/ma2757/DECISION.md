# Project only required legacy/group membership

One independent arm enumerates the exact sorted authority inventory
from one locked view, without two full copied maps, in grouped/small
legacy cases. A large legacy inventory falls back to the incumbent
snapshot path rather than lengthening the lock hold. Another arm
projects the deciding set only for the actual legacy file keys in
regroup (or skips the needless snapshot for an empty legacy list).
Preserve grouped tomb precedence, sorted exact inventory, replacement
append/fences and all grouped files after reopen. Measure physical
enumeration and actual regroup separately, with 14K grouped keys,
stale/tomb/new legacy files and a large ungrouped control.
