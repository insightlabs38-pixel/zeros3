# MA217 active: persistent cache page geometry

Closed DF45, cumulative MA216 raw source
2d388ba146159f7446f51c367fcb1620de738d8d335bf24228ec22df481d6b93.
Code around remoteDiskName, remoteDiskCache.getWithScratch/put/dropSized
and MA202 physical accounting. No remote format or payload proof change.
Probe stock inline, same-format marker-first and two separate tag-sector
group widths with independent ext4 slot-layout code. Record actual
post-sync blocks, warm probe timing, writes/reads, sparse/dense/single
slot per group, short tail and data/marker/adjacent isolation checks.
First pilot mistakenly calculated a CRC on stock missing markers; it is
excluded and retained for provenance. Corrected stock checks magic first.

Integrate 512-slot tag sectors as a lab-only alternative: it adds a
cache-name discriminator, one additional put syscall per hit cached,
conservative receipts covering both extents, and checks the unchanged
index-bound CRC. Compare stock and same-format marker-first on native
cache restart, physical accounting/pressure, short tails and overlapping
reads/writes/drops before interpreting capacity savings. Bump no durable
engine format and select no migration based on isolated measurements.
