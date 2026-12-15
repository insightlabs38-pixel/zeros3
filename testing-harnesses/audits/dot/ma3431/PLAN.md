# MA3431: qualify binary-request identity and reusable descriptor scratch
Keep the MA3427 paired allocation measurements separate. Replace only the
temporary returned hex comparison with the already-normalized digest
from the immutable sent request, and keep a single descriptor scratch in
the sequential parser. Exact payload hash, length and order, duplicate
rules, bounds, error precedence, callbacks and framing are unchanged.
Qualify actual full-cap signed mixed-case bytes and existing fetch,
upload, negotiation, replication, repair and malformed-frame controls.
