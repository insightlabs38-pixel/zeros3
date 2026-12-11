# MA1298: qualified ordered history prune with one wire cursor

Standalone patch against DF69/70 engine Git blob
`a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3`.
A zero-fuzz port reconstructed engine SHA-256
`ca3e00b09b6577d1730e54921e889cd1bc8af8add02004c5c55626619ad5a2a1`,
and producer keys were unchanged.

The prune planner streams the original ordered namespace view and
projects selected checkpoint fields directly into its existing result.
One cursor parses the wire schema for both full decode and projection.
Pinned generation references, exact age and keep-last logic, sequence
fallback, point history, authoritative metadata and journal wire format
are retained. The existing package fixture path stays available.

Ten targeted normal and ten race groups passed. The new lifecycle
fixture compares complete reports and serialized frames on a pinned
checkpoint plus a live overlay, applies the real plan, closes, opens,
and verifies the one intended surviving version of every key. Existing
scope, no-op, restore pinning, prune replay and packed-history reclamation
checks also passed. Both Linux architecture builds are preserved.

See [MA1294](../MA1294/RESULT.md) and [MA1297](../MA1297/RESULT.md)
for performance attribution. This patch changes a prune plan, not
free-space policy, independent remote proof, or public request semantics.
