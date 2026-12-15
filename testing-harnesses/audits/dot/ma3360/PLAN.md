# MA3360: read only already-resident verified whole piece bytes

LR910 ordinary evidence reduced envelope calls but not CAS
fetches or bytes. Try removing copies instead. A compressed
LZRC program entirely inside the current verified whole-piece
buffer can be read using a bounded readonly slice, without
fresh lookup or payload allocation. Raw pack window reads
already clone aliased bytes; the LZRC decoder allocates its
own output program. Do not borrow sparse spans or cross-piece
payloads. This lab scopes scratch and CAS metrics separately
from latency, with exact returned bytes and normal/race.
