# MA2642: separate capability absence from operational discovery errors

On exact final DF88, control only its capability request.
Compare ordinary old-peer 404, transient 503, a dropped
connection, and malformed success against native discovery.
An independently published new destination during this
operation distinguishes the native generation/ETag check
from fallback's normal unguarded PUT. Count actual PUTs,
versions, conflict and CLI warning equivalents.

A permissive fallback can be required for S3-compatible
endpoints and the CLI warns when using it. This is a
behavioral audit, not a blanket claim that a 403, 404, or
invalid response implies either authenticated incompatibility
or an unsafe peer. No default, transport, or upload semantics
change here. A future strict mode could refuse degradation
or require a supported conditional PUT explicitly.

The [pinned protocol](https://github.com/insightlabs38-pixel/zeros3/blob/7359d680a003548b6d5b30f6fac89a08353f1946/docs/ZEROS3_PROTOCOL.md#L287-L299)
describes conditional native commits, while its
[fallback section](https://github.com/insightlabs38-pixel/zeros3/blob/7359d680a003548b6d5b30f6fac89a08353f1946/docs/ZEROS3_PROTOCOL.md#L333-L348)
documents ordinary PutObject when native discovery is
unavailable. The distinction to surface is a change in
write guarantees, not a violation of the current fallback
contract.

All ten signed lanes confirmed the behavior. Native
discovery kept the newer independent value (two versions;
one native commit attempt, zero ordinary PUTs). Every
fallback arm instead issued one unguarded PUT, warned on
the single-file output, and replaced that value (three
versions). The controlled dropped GET was tried twice.
This pins the observed difference; it does not remove
old-peer S3 compatibility.
