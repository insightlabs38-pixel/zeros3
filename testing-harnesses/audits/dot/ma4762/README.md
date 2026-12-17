# MA4762 complete: hard process exits in the real grouped remote writer

Used the SHA-verified clean MA4760 patch on its original DF121/122
owner. In independent child processes, exited without cleanup
before pack fsync, after publish, before obsolete pack removal,
and just after removal. Every child actually used the new read
path: one signed source GET and 49,280 bytes before exit.

All four ordinary and four race cuts preserved exact signed
survivor reads and deep verification on restart. Repack retry
produced the same stock canonical pack ID. Re-offload verified
49,776 replacement bytes, positive grace held 248,640 old/new
bytes, and collection deleted exactly the old body, leaving
49,776. Normal/race metrics matched exactly. These are process
exits on ext4, not a power-loss or provider-durability proof.
An initial test compile typo did not execute a cut and was fixed
before collecting these receipts.
