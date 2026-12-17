# MA4886: bounded native v3 describe envelope

One standalone producer stamp from the pristine DF123/124 owner.
This does not stack on MA4880. The native describe handler still
collects the same internally typed item results and checks the complete
existing admission budget before any output. Wide envelopes (at least
128 KiB of captured item bodies) then emit the same JSON with bounded
32 KiB body writes and exact declared length, avoiding whole-envelope
re-serialization. Stock small responses, legacy fallback, per-item
capture, retained versions, and other batch routes are unchanged.
No on-disk, authority or protocol version change.

[MA4882](../ma4882/RESULT.md) isolated capture adoption versus envelope
serialization. [MA4884](../ma4884/RESULT.md) confirmed the simpler
envelope-only path on independently varied current/retained/missing
inputs, including 4 shared signed H2 clients (37.410 to 25.052 MB process
allocations per batch; 36.642 to 26.942 ms median wall). These are local
measurements, not broad latency or remote network claims. Further
small-item fanout testing is separate in [MA4890](../ma4890/PLAN.md).
No stable reason to add ownership/adoption complexity yet.

Eight ordinary and eight race groups cover signed H1/H2 exact bytes,
the preserved small-path framing, accepted/refused real batch budget,
early-close recovery, bounded short-writer behavior, retained/missing,
and DF86 fallback/replication paths. Three focused retire-all groups
passed. Publication is an audit artifact only, not an upstream merge.

Both Linux targets built. Forward and inverse restored byte-for-byte,
and the checked logs and artifact fingerprints are attached.
