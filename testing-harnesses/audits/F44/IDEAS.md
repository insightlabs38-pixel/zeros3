# F44 ideas beyond this audit's scope

Only ideas this audit could not test inside its storage-primitive, exact-bytes, CPU-only scope.

- **Lossy KV tiers as separate, separately keyed representations.** CacheGen-style quantization plus arithmetic coding
  gives 3.5-4.3x over quantization alone, but it changes the bytes the model sees. A store could keep an exact
  object and a lossy derivative side by side, with the codec and its error budget in the identity key, so a reader
  never receives lossy bytes under an exact key. Needs model-quality evaluation, which this audit excludes.
- **Per-namespace CAS domains inside one server.** ZeroS3 has one credential per server and a store-wide CAS plus
  `/v2/negotiate`, so chunk presence answers across all writers. A tenant-salted chunk address (and a per-tenant
  negotiate view) would allow shared hardware without the existence oracle. It is an engine-wide authorization
  and dedup change; this audit only recommends one store per trust domain.
- **Byte-plane transform in the bulk/wire codec and in direct ingest.** The codec 8 prototype acts only where packs
  are (re)compressed (repack, maintenance). The bundle, bulk v2 stream and direct-ingest paths have their own
  compressors and would need the same option and a protocol feature bit to save bytes on the wire.
- **GPU-direct load into paged KV blocks** (GPUDirect Storage or RDMA into vLLM/SGLang block tables). The modelled
  GPU breakeven of 1-5 GB/s says this matters far more than storage-side compression at GPU prefill speeds, but it
  needs GPUs and an inference framework, both outside this audit.
- **Layer- and head-selective fetch.** Some serving systems only need a subset of layers or heads (layer-wise
  pipelining, sparse attention). Token-major objects make that a strided read; a layer-major shard per object
  would make it contiguous. Worth testing once a consumer exists that skips layers.
