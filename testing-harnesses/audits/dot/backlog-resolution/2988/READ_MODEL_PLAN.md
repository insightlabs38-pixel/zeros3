# Exact TileDB zlib parent representation: qualification and read model plan

Evidence: 2955 verifies all 59 actual producer zlib frames bit-exact using the existing raw DEFLATE parser; 2956 native cost proxy, per-frame original zlib vs synthetic equivalent gzip wrapper, reduces packed bytes from 1,900,544 full-tile baseline to 983,040 proxy and all exact wire after repack. It is not the real parent representation and does not justify a general default. 2982 introduces the independent native wrapper child and exact producer parent graph behind an experimental selector; optimizer admission is deliberately held.

## Closure and source identity

- The parent is an ordinary exact concat of raw source spans and derived wrapped members, original output size unchanged.
- The wrapper child records six original zlib bytes (header and Adler trailer) and one exact synthetic gzip child. Derivation verifies the whole synthetic child output digest, checks its canonical header and expected length, and returns only its exact raw DEFLATE body plus stored original wrapper.
- The actual encoder verifies the original zlib producer frame through existing bounded generic tile decoder, exact compressed wrapper proof and complete original manifest proof. Old readers must refuse the new explicit feature before optional root publication or native transfer. Ordinary materialization remains available under the existing transfer policy.
- Arbitrary zlib streams and other generic tile filter pipelines are outside the initial candidate. Native selector requires the actual modern unencrypted single-GZIP framing header and full structural check; unsupported regions can remain exact raw spans. A candidate with no represented child is refused.

## Pricing, not proportional approximation

Current decoder intentionally rebuilds the complete wrapped member even for a one-byte selected range. For every intersected wrapper member, price the full native dependency closure and bound decoded work by the exact plaintext member of its nested gzip graph. Root/member recipe proof reads and component identity checks remain charged. Raw runs use ordinary native concat range components.

A closure union may share decoded CDC chunks across different wrapper frames; physical storage and transfer charge unique components, but decode CPU and actual repeated source fetches are per selected frame unless there is a qualified cache policy. Use current read-model mark/component abstractions rather than treating the synthetic gzip wire length as a physical request. Preserve the existing model for ordinary concat and other codecs. A parent combining a wrapper with another existing derived kind must either model all selected child behaviors or use the conservative current model; do not silently classify unexpected nested forms as raw.

2984 will instrument actual selected header and middle requests on stratified real first/middle/last frames across tiles, fresh source per sample, comparing full closure logical bytes, actual requests, decoded length, compressed length, and CPU. Use measured medians and worst practical envelope to choose transparent fixed/decoded/wire rate; capture adverse first-frame and small/mixed cases. Do not reuse coefficients from CRAM or BGZF simply because wrappers are both compressed.

## Required native qualification before any automatic admission

1. 2982 complete actual family exact source/range and native authority peer refusal/import, repack/deep. Compare actual native packs and total store against original whole tiles (not the frame-level proxy). Record fallback count.
2. 2984 exact controlled replay cost facts. Test cold and kept native roots; a kept representation must get the same correct cost classification as fresh one.
3. Add selected-read model only to this new kind/parent shape, version the read-cost cache key so no stale prior model is reused, use actual closure/CPU evidence. Enable ordinary candidate selection only under existing codec replay/tier policies if workload pricing justifies.
4. Re-evaluate archive/mixed/hot policies and actual physical family; avoid claiming universal benefit just because the archive family beats raw. Direct native transfer may carry a larger expanded closure; verify existing would-transfer byte budget and fallback rather than bypassing it.
5. Normal, producer identity, race, exact patch replay and focused source/authority controls. Preserve independent dependency #632 only; do not combine with CRAM or metadata patches prior to final backlog integration.

A future archive candidate may use a canonical decoded body via existing gzip builder. Qualify this explicitly: no uncharged implicit canonical body or source-ordinal assumptions; if the parent cannot express exact canonical ownership and read pricing, keep ordinary independent native CDC child and price that first. No blanket body sharing claim from the proxy.
