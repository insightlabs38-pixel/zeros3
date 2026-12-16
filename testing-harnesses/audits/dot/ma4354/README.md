# MA4354: clean source LIST projection for replication

Keep name and size, not unused timestamp, ETag or storage class,
in this client's discovery roster. Full signed server LIST and
per-object descriptors remain unchanged, as do ordering,
enumerate-before-writing, destination checks and metadata
preservation. The independent MA4338 experiment measured 10.1%
less discovery allocation across 2,048 keys over three signed
pages, not a whole replication speedup.

Ordinary/race three-page exact key/size discovery, malformed
schema controls, ordinary small/multiple/weird keys, signed
prefix-mapping/metadata preservation and DF99 authority cases.
Both Linux builds, one clean producer stamp on frozen owner,
and byte-exact forward/inverse patches. Standalone; do not stack
the experimental partition or commit accounting factors.
