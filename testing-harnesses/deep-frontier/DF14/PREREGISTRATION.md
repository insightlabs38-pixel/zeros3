# DF14 preregistration

Begin at verified DF13 closure `63a69c7`. Keep existing authority,
pack, and namespace behavior as the controls. Do not optimize
similarity ranking or start DF15.

1. Inventory real sealed stores by physical record, full digest,
   representation root and edge, manifest, authority, namespace,
   history, snapshot, similarity, locator, and filesystem allocation.
   Calibrate with ordinary CDC, native XD/structural representation
   and the existing fine-grained MDN case. Count checksums, duplicate
   locations, resident routing arrays, and external scratch separately.
2. Compare three architectural alternatives. Pack-ordinal routing
   can reuse the full key in the existing pack index; charge extra
   index reads, binding and collision verification. An ordered
   exact dictionary can elide the shared prefix of sorted digests
   without delegating membership to a different file; measure
   its remaining high-entropy identity cost and page work. A pack
   metadata plane can keep one authoritative key per identity and
   derive physical offsets from lengths. Compare a compact exact
   index and a header-derived index in original record order,
   including scan and repair implications.
3. Use the strongest justified native integration with a separate
   opt-in and reader compatibility. Test real external construction
   and signed PUT, HEAD, whole and sparse reads, duplicates, reopens,
   corruption, stale pack bindings, GC/maintenance, and transfer.
   Preserve existing verification contracts and distinguish fallback.
4. Scale serialized metadata with deterministic uniform SHA-256,
   multiple locations, collisions and skew to approximately a million
   entries. Measure memory and I/O by phase. Compare sparse change
   rewrite and coexistence accounting independently of query time.
   Establish physical break-even with the measured DF12 MDN data.

Development may reuse MDN and Lua from DF12, jq from DF13, and
generated controls. Held inputs are two originally unopened authentic
raw tar histories, caniuse-lite npm structured data and GNU Hello
source. `fixtures.tsv` binds the gzip sources. Use exact gzip expansion
with no extraction-time normalization. Reacquire in reverse and
freeze the chosen native lanes before opening performance evidence.
