# MA1188: right-size verification scratch without removing proof

MA1182 found copy and stage verification dominate real moves. The current
verifier first structurally validates every entry, then allocates payload
and decode buffers sized to the maximum possible record. Compare building
them from exact validated entry maxima, with an alternative bounded
reusable verification workspace. Do not remove any record/header/digest,
body checksum, source/staging proof, sync, callback ordering or error.
Test raw and compressed native packs, small versus maximum-size record
controls, independent verification, native move allocation and CPU. An
extra full index traversal may lose on wide normal packs; account for it
before selecting a guard. Do not combine with MA1181 in the first screen.
