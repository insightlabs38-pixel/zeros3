# MA1243: physical-pack holdout for known-key transfer overlap

Read MA1237's four-pair loopback experiment as a scheduling signal,
not a throughput result. Use two native sealed pack geometries (a
short last part and multiple waves) backed by actual release sources
with distinct per-record inputs, not MA1237's repeated extent
composite. Obtain the destination key from the real pack identity,
as a single-pack offload does, and retain full-object verification.
Compare precomputed vs overlapping signing on the same four-slot
positive-path test sender, with and without a fixed 2 ms loopback
part dispatch delay. Preserve the original digest/callback and origin
verification. No engine patch, external bucket, or policy change.
