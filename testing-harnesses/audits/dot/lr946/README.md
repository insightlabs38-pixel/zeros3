# LR946: price a bounded window of observed pack atoms
Use MA3866's exact per-call source traces as input, when available.
Run `python3 price-trace.py ../ma3866/raw/focus.log` from this directory
after MA3866 finishes. The checked-in smoke result is synthetic only.

The report verifies byte sums, keeps cold/warm scopes, records within-call
duplicates, and prices only sets of two through ten distinct packed records
in a single call on one pack. It never coalesces across packs or serial
calls. This is an optimistic **subset** geometry model, not observed GETs
or a whole-system latency assertion. Dependencies may only become known
after earlier authenticated reads, and simultaneous plans may exceed shared
resource limits. A plan must still use actual complete authenticated record
headers and payloads for each demanded record; gap fetching is not trust.
