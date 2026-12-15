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

## Native holdout (MA3866)
All 1,026 cold/warm trace lines agreed ordinary vs race, and the
modeled output agreed exactly. There were 385 singleton call/pack
groups, seven large groups belonging to dense materialization, and
only three small multi-record groups. None of those three offered
a legal merge within the tested 256 KiB span and 0–64 KiB extra-byte
caps. The excluded dense groups had 210 zero-gap adjacent pairs;
don't count them as new wins without comparing existing pack reads.
Warm decoded controls had no source observations.

This was a generated native fixture, not representative production
traffic. The evidence supports spending the next sparse pass on
reducing repeat demand or clip assembly, not widening pack reads.
