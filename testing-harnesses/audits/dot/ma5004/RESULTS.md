# MA5004: 96-pack pristine no-op stays exact under race

All six per-epoch reports matched byte-for-byte across ordinary and race
after removing log location prefixes (allocator/block counts, pack counts,
retirements and writer bytes). One-source: reported 13,474 writer bytes
over three epochs, all 96 IDs and ext4 allocation unchanged (786,432 B).
Eight-source: 96→75 physical pack files, 786,432→700,416 allocated bytes
over three epochs. Every one of the 96 bodies per arm was signed and
byte-exact after reopen, with deep verification. Exact binary fingerprints
checked even after lossless scratch archiving; no test was repeated.

The smaller standalone CLI MA5006 corroborates this under a different
input geometry. Reported writes are not storage-device counters. There is
no production change in MA5004. MA5014 tests the already verified exact
byte-identity check only on the unusually narrow merge-only singleton.
