# LR1176: stream at the typed wire boundary, not the manifest boundary

ZeroS3 DF123/124 already stores the current manifest as verified packed
digests and ends. MA4876 showed that re-expanding this representation to
Go strings and then buffering JSON is unnecessary for wide descriptions.
The receiving side still buffers the entire bounded HTTP body and then
decodes it. These observations describe different allocations.

[Go's JSON v2 design](https://go.dev/blog/jsonv2) adds streaming semantics
at the reader/writer boundary. The [migration guide](https://go.dev/doc/jsonv2-migration)
documents v1/v2 differences in duplicate names, invalid Unicode, field
matching, map/slice representation, and errors. The locally installed
Go 1.27.0 source includes jsonv2-tagged code. Check which files the
default toolchain actually selects; a source tag alone does not determine
the default build configuration.
Do not change the repository-wide experiment/build configuration.

[ACOS (FAST 2026)](https://www.usenix.org/conference/fast26/presentation/baron)
and [DPA-Store (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/schimmelpfennig)
stream data in fundamentally different deployments. They motivate separating
representation materialization from transfer, not copying their throughput
claims. [Cloud Storage's partial JSON resources](https://docs.cloud.google.com/storage/docs/json_api)
are also a useful architectural contrast: send fewer fields only when a
new or negotiated contract permits it. MA4880 keeps the entire v1 body.
[CloudTS](https://www.usenix.org/conference/fast26/presentation/zhang-kai)
is precedent for compact metadata, but that does not remove verification
requirements or justify caching serialized descriptors in ZeroS3.

The hosted geometry models the stock doubling reader (separate EOF read);
it is not a benchmark. The isolated Go experiment extracts the actual
descriptor declarations and bounded reader.
Compare duplicate controls (read complete + v1-compatible JSON) with Go
JSON v2 UnmarshalRead using v1 options. Demand typed parity on canonical
and compatibility fixtures, one complete JSON value, bounded read bytes,
and explicit native allocations and CPU. Native, signed retry/cancellation
must be validated separately before any application-path recommendation.

For the 762,296-byte signed body from MA4876, the model predicts 1,810,360
bytes of cumulative reader buffer capacity plus copying with unknown
length, versus 762,297 with known length. The two MA4876 controls already
used the known length; don't double-count this model as a second win.
