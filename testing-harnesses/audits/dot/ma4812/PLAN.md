# MA4812: typed key-only inventory, native standalone model

Reject early-dispatch streaming. Current restore and its batch
mapping only need snapshot summary and entry keys to discover
objects; each actual object descriptor still has its current
identity, metadata and witnesses checked during restore. Test
streaming typed decode of canonical server shape with a key-only
result, not beginning any work before the complete JSON accepts.
Type-check even fields discarded from the row. Require exact
summary and ordered keys vs full buffered reply/unmarshal,
including Unicode/escaped text, empty snapshot, bad/truncated
or trailing response. Duplicate/unknown/reordered top-level
shape needs stock fallback, not narrower wire behavior.

Compare controlled 40k/150k row disk fixtures under normal/race
and measure both total heap allocated and retained heap after GC.
Use the pinned readPeerBody loop exactly, with two unknown-length
controls and an explicit, cheaper known-length stock control.
Also test retaining that exact known-length transport buffer and
then doing key-only decoding, the easier fit for stock fallback.
This has no real HTTP, tree migration or engine change. Full
integration needs preserved response-size and retry semantics
and tests for fallback, transfer failure, and no partial commit.


Full streamed integration must preserve precedence of a late
read/size error over an early JSON/type error (stock reads first,
then parses). Test with drain-to-EOF under the same bound, retry
only those transport conditions stock retries, and never re-fetch
different snapshot bytes as a canonical-shape fallback.
