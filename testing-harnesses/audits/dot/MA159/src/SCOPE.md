# MA159: V4 namespace checkpoint open, exact one-pass proof

Pivot from the cold dictionary series to warm shared-open cost.
Latest selected source nsAdopt runs whole-file SHA-256 verify and then
g.check re-reads every ordered object/history page to verify CRC,
directory boundaries, row payloads and bucket counts. MA9–11 on an
older baseline covered journal replay buffering and checkpoint hash
publication; this is the V4 generation's own double read at open.

Measure bytes requested and wall time with real V4 generation files.
Test one sequential bounded pass with independent hash/key proof and
an independently bounded pipelined page-production consumer. Compare
bucket-count scratch if proof remains CPU-bound. Preserve all
directory/page bounds, payload semantics, malformed-but-checksummed
refusal or rebuild, and exact error precedence (journal contradiction,
whole-body checksum, then page/row damage). Preserve operator rebuild
behavior, journal witness binding and no format/layout changes.
Use existing defensive native recovery tests, not data forged for
vulnerability reproduction. Report warm page-cache numbers separately
from physical I/O; no disk-cold or power-loss claim.
