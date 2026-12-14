# MA3137 · What the physical scrub byte budget counts on cold stubs

Inspect both local and cold-offloaded packs using the official DF95/96
engine, a signed loopback object store, and existing engine fixtures.
Compare a too-small budget that assigns no pack, exactly one first
pack, and the suffix resumed from its last identity. Report assigned
file lengths, actual local block allocation and remote GET body
bytes separately. Verify all object bytes after reopen, and compare
reports before/after offload except for networking/cost counters.
Test single-pack objects and bundles. No policy, format change or
network-budget promise until the exact measured scope is clear.
