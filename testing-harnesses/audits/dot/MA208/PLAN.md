# MA208: Footprint of native legacy scan and seal staging

Audit the default J1 full-open and adopted-checkpoint scan, independently
compare the logical seal segment read buffer, and keep the borrowed view
out unless it earns an end-to-end improvement. Preserve sequence, limits,
CRC, recovered offsets and order, and keep-owned payloads. Use true ext4,
five initial whole-open fixtures plus a log exceeding 1 MiB, and exact
object contents on restarts. For seal, use cloned real fixtures and
compare logical hashes, stored bytes and physical block receipts; no
durability change. Qualify exact prospective selected source with native
checkpoint, sealed replay, DF45 producer guard, standalone build and vet.
