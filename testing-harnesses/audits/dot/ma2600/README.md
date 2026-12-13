# MA2600: optional identity projection for native batch destinations

Replay MA2593's single-object result on native batch directories
and recursive replication. Only the initial destination lookup
requests the projection. Source descriptors and the full lookup
used to resolve a lost commit retain every ordered chunk. An
explicit response marker distinguishes an agreed projection
from a full response; full consumers refuse projected items.
Legacy peers can ignore the request and send their usual full
descriptors. Mixed signed 65 MiB and full/file-not-found cases,
directory ambiguity/ordering and real recursive checks qualify
the narrow protocol change; no data format changes.

Validated on exact final DF88 with six focused and six race
groups. The 65 MiB object had 976 descriptors; its signed
native-batch item's response shrank from 91,317 to 386 bytes
without changing identity, version, content type or metadata.
The same response retained complete source descriptors
and the missing item. Both older-full-response acceptance and
refusal by a full-only consumer were checked. These are exact
response body bytes, not whole-transfer time.
