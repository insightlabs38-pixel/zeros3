# MA1281 supplemental codec qualification

Identical engine SHA-256
`ab4fa8458d133df23bf899d07ede6d2253b968b1e8fbf5c8b4ea2d173dccb8f7`.
Four extra normal and race groups passed: raw span, blocked span,
read-index parser, and native recode/offload. Raw range traffic was
28,672 origin bytes indexed versus 88,064 baseline; blocked was
25,088 bytes. Native recode wrote 1,558,396 bytes for 4,608,000 logical
bytes and offloaded one pack as one object. These exercises qualify
coverage; the indexed-vs-unindexed bytes are existing DF23 behavior,
not a new per-read improvement attributed to this patch.
