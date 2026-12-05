# LR44 sources and transfer boundaries

The cloud browser exported all ten full PDFs listed in
[the access receipt](raw/browser-access.tsv). The notes below distinguish
the experiments reproduced here from analogies and exclusions.

- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf),
  §§3–4: a range-oriented key avoids redundant per-block geometry, while
  overlap and fragmentation are explicit design costs. Use monotone lengths
  for immutable contiguous frames; we do not transplant its mutable index.
- [CloudTS, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-kai.pdf),
  §§3–4: dictionary IDs replace heavily repeated tags while data/metadata
  remain independently referenced. Test exact Huffman table interning,
  not a global cache, network timeseries architecture or a shared corpus ID.
- [RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf),
  §4: block composition/hotness can change both compression and read
  amplification. Keep logical frame order; compare metadata grouping and
  price enclosing pack bytes rather than just reported raw payload.
- [FlatStor, PVLDB](https://www.vldb.org/pvldb/vol19/p1-zhang.pdf),
  §§3.1–3.4: an embedded index and partitioned typed streams allow point
  access without materializing unrelated modalities. The transfer is
  separated directory and page proof, not FlatBuffers/FSST dependencies.
- [Eureka, PVLDB](https://www.vldb.org/pvldb/vol19/p631-wan.pdf), §4:
  fine-grained independent data and index block geometry must be charged
  jointly. Test shadow metadata page sizes at equal exact source/replay
  work. The lossy scientific data method does not transfer.
- [Blaze, PVLDB](https://www.vldb.org/pvldb/vol19/p279-viotti.pdf),
  §§3–4: reuse compiled validation structure and reduce unnecessary memory
  allocation, not validation. Test typed encodings with the literal stock
  semantic validator factored into a common function.
- [Streaming JSON Validation, PVLDB](https://kmamouras.github.io/papers/streaming-JSON-validation-VLDB-2026.pdf),
  §§5–6: stream validation can proceed without a complete materialized parse
  tree. Maintain all bounds before access, and measure inflation,
  JSON materialization and native validation separately. No parser-library
  change or security trade is inferred.
- [Gareau and Lemire, November 2026 preprint](https://www.jaelgareau.com/en/publication/gareau_lemire-vldb26/paper.pdf):
  on-demand materialization can fuse field selection and parsing; their
  separate NDJSON document workload does not apply to a single authenticated
  recipe. A page/field selection analogue is tested only if all needed proof
  is preserved.
- [The Price of Random Access, September 2026 preprint](https://arxiv.org/pdf/2609.16731),
  §II: distinguish stream payload from total archive/index price; coordinates
  can use prefix positions. Do not import absolute-offset compression ratios
  or assume that small metadata pages are free.
- [CakeMask, FAST 2027 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-yan.pdf),
  §§3–4: separate compact stable state from exceptional state and count
  the residual cost. The direct analogue is common default/alias bits with
  exact exceptions. No mutable visibility layer or write claims transfer.

LR18 and LR27 already addressed broad binary validation and schema
dictionaries. Here the evidence operates on an actual kind-18 cold parse,
its expanded size limit, frame/source proof, repeated code lengths, and
digest aliasing. LR42's ZIP replay indexing is treated as a separate layer.
