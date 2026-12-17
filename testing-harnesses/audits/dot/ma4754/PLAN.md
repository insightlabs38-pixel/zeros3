# MA4754: conservative carry guard on a real corpus

Pin 96 distinct raw slices of the exact DF121/122 source text,
not the random-data fixture in MA4752. Compare stock, the same
adjacent batching, and a stricter gate: the entire staged raw
batch must be a single contiguous run in one immutable remote
source (split into bounded reads). Use 16/48/64 surviving records,
contiguous and spread, exact pack IDs, normal/race signed readback,
and physical grace collection. Report requests and bytes; no
provider p95 or compression-on benefit claims. The strict path
may skip useful separate clusters to avoid speculative overhead.
