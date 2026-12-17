# MA4864 lead: avoid copying the immutable chunk list to describe it

On DF123/124, `handleSyncDescribeObject` and
`handleSnapshotDescribeObject` each allocate and fill a second slice
from `man.Chunks`, even though current `chunkRef` and
`syncChunkDescriptor` are identical two-field JSON shapes. This is
independent of avoiding client body concatenation in MA4854/4860.
A 64-bit backing slice nominally requests 24 bytes per reference
(18,432 bytes for the measured 768 references), before allocator rounding.

Do **not** use unsafe conversion, or alias the request and storage types
globally. A response-only overlay can supply `[]chunkRef` to the existing
encoder while keeping the wire request type unchanged, with an exact
field/tag compatibility assertion and wire-golden tests so future
storage-only additions cannot silently appear in signed results. The
[Go type/assignability spec](https://go.dev/ref/spec#Assignability)
and [JSON field selection rules](https://pkg.go.dev/encoding/json#Marshal)
support a typed shape assertion and shallower field selection. Exact
byte order and nil-versus-empty behavior are test obligations, not
inferred compatibility. A nil manifest slice must still send `[]`,
not `null`, as the stock conversion was nonnil on empty input.

Check empty, short and wide actual manifests, repeated ordered refs,
live and retained versions, authenticated snapshot reads before/after
session reuse and current-object replacement, and genuine HTTP/2.
Borrow only an immutable, already verified slice for a synchronous
encode. Measure server/process allocations and wall/CPU distinctly;
do not presume the savings justify a larger encoder or a rollout.
Preregistered lead, no native proof or implementation selected here.
