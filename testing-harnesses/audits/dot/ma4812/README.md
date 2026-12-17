# MA4812: smaller retained inventory, slower decode

Native isolated Go model, not a running ZeroS3 server or a
restore benchmark. The pinned stock response read loop was
copied verbatim; stock known and unknown lengths were compared
to direct typed streaming and to typed decode of the unchanged
known-length buffer. Two disk fixtures, four rotated rounds
and five arms: 40 samples per ordinary/race lane. Exact
summary and ordered-key digests checked, including typed errors
in discarded late fields, exact byte cap, trailing/truncated
data, and fallback to stock for noncanonical layouts.

At 150,000 entries (42.15 MB of JSON), median after-GC retained
heap fell from 28.60 to 7.75 MB both with direct streaming and
with the unchanged stock response buffer. Ordinary total
allocation fell from 135.03 MB (known-length stock) or
202.14 MB (unknown length) to 52.25 MB streaming or 94.38 MB
hybrid. **Ordinary decode slowed from 213 ms known-length
stock to 335/331 ms.** Under race, both key-only arms retained
less but allocated *more* and were slower than all stock arms
in every wide round. The 40,000-row case had the same retained
heap/time tradeoff. See statistics for all comparisons.

No default or wire-format change. Retained heap is not peak
memory, RSS, network behavior or end-to-end restore time.
A follow-up tests buffered compact typed materialization without
the per-row streaming decoder overhead (MA4814).
