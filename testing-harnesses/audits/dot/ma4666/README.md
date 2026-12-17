# MA4666 complete: canonical signed-registry seal with one marshal

Standalone patch for DF119/120, pinned to `4b7e0994261e6f816ebd23e873824d4ab6fb2f01`.
It hashes the same canonical empty-digest bytes and fills the recognized final digest
slot, using the generic sealer otherwise. The reader, validation, fields, and limits
remain unchanged. Do not stack this producer stamp on another standalone patch.

The generated and generic outputs matched byte-for-byte at five native sizes,
through 32,768 roots plus 4,096 release identities (10,666,313 bytes).
The generic reader independently accepted every candidate output. DF38 registry,
release, init, and takeover crash-cut controls passed in ordinary and race modes.
Linux amd64 and arm64 builds and an exact reverse patch passed.

The isolated [MA4636](../ma4636/README.md) experiment measured 24.84 to 14.17 MB
allocated at the largest shape. This seal validates the implementation and wire
compatibility; it is not a new end-to-end performance estimate.
