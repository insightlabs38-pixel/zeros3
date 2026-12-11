# MA1461: qualify exact ZMF4 encoder capacity

The standalone patch sizes the output from the same compact field decisions used to serialize it. It reuses the parsed first digest when already checked for the optional equal object digest. The codec format, canonical bytes, feature fence, validation, fallback, stored digests and existing producer keys are unchanged.

21 signed native PUT/GET pairs used real compact manifests over empty, small and multi-chunk bodies, including custom content types and metadata. Stored manifests re-encoded byte-for-byte with exact requested capacity and all object bodies matched. The differential, golden, mixed-generation and producer identity checks also passed normally and with race (five tests in each lane). The stamped source reconstructed without fuzz, and Linux amd64/arm64 built.

[MA1459](../MA1459/RESULT.md) measured the common 85-byte manifest allocating 96 bytes instead of 288 in the isolated encoder. This is not an object storage savings or a whole-PUT latency claim. [Patch](zmf4-exact-write-capacity-df7172.patch) · [Focused tests](focused.log) · [Race tests](race.log)
