# MA357: Cross-member prefetch in one remote bundle

**No default.** The planner groups by pack-body pointer, so two members of one bundle can produce separate HTTP range requests. A candidate grouped by exact root, object key, stored digest and object size. A narrower arm merged only when page coverage was adjacent, leaving sparse plans as separate per-member requests. Neither changes which bytes are accepted by readers.

Three matched loopback runs, with all target bytes checked:
- Adjacent members: both variants 2→1 GET, unchanged 32,768 bytes.
- Sparse members: broad grouping 2→1 GET but 32,768→98,304 bytes; adjacent-only unchanged.
- Same root/key with different declared object identity: neither variant grouped the two tickets.

To test whether this situation occurs on the native path, replayed the real DF22 production-format generated histories and remote offload. Across 416 exact current reads there were 359 nonempty plans, none using a bundle. The explicit archived-version follow-up tested 288 more exact reads against independently regenerated original bytes; it observed 256 nonempty plans and 92 tied to bundle identities, but zero request plans used two same-identity members. This does not exclude longer or different histories. It does reject merging by default without workload incidence data; the adjacent-only arm additionally has unqualified reservation behavior for an oversized merged span.

Apply selected.patch or adjacent.patch independently to MA352 exact raw dbf9fc0984c7763406924c68fb66da0f2429da1717e679bb252f402e99c83f99. Compile the standalone signed backend test with the corresponding source and set MA357_EXPECT to two (stock), one (broad), or adjacent (use the differently named adjacent test file instead of the other test file). The observation-only patch applies to MA354, and the history replay needs the ordinary DF22/DF38 package test helpers. The first geometry build was interrupted when an old shared Go-cache object disappeared; no tests ran on that attempt. Both the current-only retry and the final historical panel passed.
