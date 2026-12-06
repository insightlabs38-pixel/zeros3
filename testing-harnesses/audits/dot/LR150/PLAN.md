# LR150 frozen pilot

Prior LR137 proved offline packing of namespace archives; not repeated as
a standalone result. New target: preserve the *existing snapshot root
and page IDs* while reclaiming after snapshot expiry. Build physical files
and read via native tree walker post-reopen, no new engine feature.
Current ext4 loose immutable pages are the principal comparator.

Same authenticated stock ZMP1 bytes for all arms. Page packs are grouped
by first-observed publish epoch, with 64 KiB and 256 KiB segment cutoffs.
For each: drop wholly dead slabs only; also punch only complete aligned
blocks within contiguous dead record spans; also compact if half the
stored payload is dead (compare rewrite and transient allocation).
Expire one prefix root at a time. A dead digest is never reused after
retirement in this pilot; live addition plus resurrection, concurrent
publication and durable activation must be qualified separately.

All tests use current fixed stock trees. Charge full on-disk index plus
record data, allocated ext4 blocks, physical survivor bytes copied, new
files, span counts and one exact read per native page. Compare to MA230's
7 KiB retree separately: it changes page identities; packing does not.
Do not select based on initial footprint alone. Positive is final kept
ext4 blocks at least 10% below loose on both reserved real Git and
variable-row histories, without final validation differences; show
peak bytes before/during reclamation and disclose extra index state.
