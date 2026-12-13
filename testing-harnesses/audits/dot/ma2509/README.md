# MA2509: can exact-format row writing help the DF86 batch envelope?

MA2491 qualifies a single commit but the new DF86 window code uses a separate generic batch envelope. Extract exactly the active combined source's envelope and commit types. Compare Go JSON stock A/A with an exact-format prototype that writes row bodies once into the batch output; generic formatting and safe fallback still handle headers, small inputs, nil/empty rows, unusual values and metadata. Check raw bytes across small files, larger rosters, crafted escaping and a real release descriptor input. Codec-only evidence; do not touch branch, batch limits, protocol, fallback or sender validation.

Result: all 48 measured rows matched the stock bytes. Mixed envelopes dropped
from roughly 0.37–0.40 ms to 0.14 ms; the release-derived roster from
0.50 ms to 0.24 ms. Small envelopes used ~70% more allocated bytes. The
3 MB lane had substantial A/A and allocator variability; no stable
large-lane ratio is claimed. Follow up on actual signed directory transfer
and separate preparation from encoding before recommending a formatter.
