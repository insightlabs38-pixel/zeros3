# MA3486: exact native signed-stream buffer composition
Compose MA3465 plan-sized wire scratch and MA3475 verified decoded
reuse on the immutable DF104/105 owner, keeping bulk MA3463 separate.
Ordinary seven groups, runtime race six, both Linux architectures
and exact forward/inverse. In both lanes, held 16 real signed peer
streams simultaneously with one verified maximum-sized DEFLATE
member each. Released peers together and read back all 32 distinct
compressed/raw bodies byte for byte. Existing signed wire-select,
malformed-frame, resume, and verified-prefix controls passed.

No protocol bytes, supported range, admission cap, persistence or
signature validation changes. This qualifies the exact composition,
not a new allocation benchmark. Use this or the relevant standalone
native patches, not both. The additional compressed-prefix test
[passed in MA3487](../ma3487/README.md) on this exact stamp.
