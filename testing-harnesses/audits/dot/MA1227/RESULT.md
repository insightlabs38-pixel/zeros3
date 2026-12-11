# MA1227: bounded verifier scratch for serial remote recall

The standalone DF69/70 patch borrows only the qualified serial
verifier workspace for recall. It doesn't alter tier copy, network
scan windows, staging bytes, SHA proof, sync, rename or retirement.
Copy/verification flags and producer keys remain unchanged.

MA1223 measured ~40–46 MB to under 10 MB cumulative allocation
on 24-pack recall with exact pack bytes, same GET counts and wire
traffic. This clean artifact checks correctness and capacity scope,
not a different throughput claim.

Seven focused groups passed both normally and under race: physical
pack equality and 28 signed ranges per run across bundled and
unbundled recalls, DF22 offload/recall, raw and both restartable
codec spans, ordinary tier lifecycle and producer identity. Both
Linux builds passed, with no ARM execution. The independent patch
reapplies with zero fuzz and doesn't require the MA1195 tier changes.
