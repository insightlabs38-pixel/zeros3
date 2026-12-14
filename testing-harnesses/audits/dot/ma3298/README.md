# MA3298: Standalone multipart mark-merge patch

Apply the [patch](sealed-df9798-multipart-mark-merge.patch) to
DF97/98 close `0fdbf475832f35958a30492e6ac991f73e5df0e1`,
engine `aa73397937384e88f2646b2417ef8ce3327ffb0d`. This is an
independent stamp; do not stack it with other stamped alternatives.
The [inverse](reverse-df9798-multipart-mark-merge.patch) restores
exact owner bytes.

Format part diagnostics only if there is an error. With no observer
fold the same validated digest directly into the same live sets.
An observed root still supplies the previously owned validated
reference slice in the same order. No new cache, lock, storage,
scope, acceptance or hash condition.

All ten focused groups passed in each ordinary and race lane.
That includes producer identity, valid/invalid observer/dependency
matrix, actual aborted-part collection, tier rebalance, repair
and signed LIST after restart. Linux amd64 and arm64 built.
Stamped engine: `21a8078162ab6427f881277a15f7dd9c322ea29b`.

[MA3296](../ma3296/README.md) measured 1.55 MB to 0.625 MB
allocated for a local mark of 8,193 added valid parts. This
qualification does not claim a reduction in capture-lock hold
or an isolated storage-footprint improvement.
