# DF8 literature and prior-engine audit

## Which string is being compressed

Let a wire frame have output interval `[a,b)` in bits, target block
metadata `H`, and typed decisions `T`. DEFLATE's codebooks map symbols
to unique bit codes in that block. Once `H` and the original token
symbols and extras are specified, the encoded bits are determined.
The LZ expansion window is irrelevant to serializing those decisions.
It is needed to validate the original load and its plaintext identity.
Wire distances in the legal domain 1–32,768 have a unique symbol and
extra-bit pair. Length 258 can arise from two token spellings accepted
by the exact parser, so a numeric match length by itself is an unsafe
normalization. Literal values and match length decisions can share a
typed skeleton alphabet. A distance stream indexed by match ordinal
then omits literal placeholders. Record exact dynamic header RLE syntax,
stored block bytes, container envelopes and pad bits outside the shared
alphabet. [RFC 1951](https://www.rfc-editor.org/rfc/rfc1951) ·
[RFC 1952](https://www.rfc-editor.org/rfc/rfc1952)

## Applicable structure

- Kempa and Prezza's attractor hits an occurrence of **every** substring
  in a single defined text. A small attractor implies a family of
  access structures, with bounds in word RAM. It does not price a
  subset of immutable records, entropy-coded output offsets, hashing,
  or fetches. With ordered typed decisions as text, repeated exact
  phrases can use the same immutable definition at different target
  bit phases. We can use crossing local anchors to nominate spans.
  A sampled coverage set gives no guarantee of being a text attractor.
  Kempa et al. define the length-restricted version and use suffix-tree
  intervals for coverage, motivating measured recall and a tiny exact
  coverage oracle without claiming to solve minimum attractor.
  [STOC 2018](https://arxiv.org/abs/1710.10964) ·
  [ESA 2018](https://doi.org/10.4230/LIPIcs.ESA.2018.52)
- HRLZ parses versions as substrings of related versions and uses a
  rooted directed hierarchy to reduce phrase count. Its minimum
  arborescence is sound for fixed independent edge costs. A physical
  store with shared records, dropped versions and rounded packs does
  not have independent costs. Compare flat shared immutable reference
  pages with an acyclic grammar whose children reference other
  decision structures, independent of the version objects. Reconstructing
  a compressed parent object's wire to extract its decisions repeats
  the earlier predecessor-chain cost. [SEA 2023](https://doi.org/10.4230/LIPIcs.SEA.2023.18)
- Locally consistent parsing uses symbol neighborhoods to preserve much
  of a parse under changes and repeatedly promotes blocks into new
  symbols. Use bounded content-defined leaves and locally chosen
  boundaries on child IDs as a testable approximation. Forced cuts from
  maximum sizes and wire-block restarts can break consistency. Equality
  requires exact comparison or cryptographic identity after nomination.
  A hash hit is neither a proof of optimal factoring nor an authorization.
  [Dynamic strings](https://arxiv.org/abs/1511.02612)
- An SLP derives one string from an acyclic ordered rule expansion.
  Stored expansion lengths support indexed descent in the symbol
  domain. Bit-packed indices reduce the cost of locating grammar
  symbols. Neither supplies target DEFLATE bit lengths across reused
  occurrences with different output tables. Measure frame-local
  expansion, charged rule pages, locator fanout, and target bit-range
  reconstruction separately. Start with existing whole-block wire
  boundaries and exact frame digests. Secondary cases may measure
  smaller restart granularity without making a DF10 execution claim.
  [SEA 2025](https://doi.org/10.4230/LIPIcs.SEA.2025.12) ·
  [Compressed text indexing](https://arxiv.org/abs/1803.09520)

For a fixed finite catalog, each candidate decision representation has
an immutable record set. A chosen alternative pays the union of these
sets, plus its charged target-private bytes. A relaxation can omit
shared lengths or navigation entirely, or allow all available phrase
uses free. If the resulting optimistic cost still exceeds the
incumbent, the negative applies only to the declared catalog and
fallbacks. Serialized table costs, joint symbol statistics and an
unknown better partition invalidate any universal claim. Target
overlap with an independently retained object cannot be billed as a
new allocation unless the data or representation actually differs.

## Differences from prior ZeroS3 paths

- GF3 mines byte phrases from source objects, then stores repeated
  spans on charged native pages and uses XD byte programs. Its
  synthetic win did not survive authentic archive comparisons. DF8
  phrases can share the decisions behind different Huffman-coded bytes.
  [GF3](../../grand-frontier/GF3/README.md)
- GF7 references source wire positions and source Huffman tables.
  DF2's compact spans keep subsets of these wire bits, its dictionary
  study shares predecessor packet bytes, and its composed plans replay
  predecessors to supply further wire. DF8 records contain no source
  wire location or source object identity. [GF7](../../grand-frontier/GF7/README.md) ·
  [DF2](../DF2/README.md)
- DF3's graph demonstrates pack rounding and discounted shared bases.
  Reuse native inventory, proof and placement. Do not treat a
  match count or payload-only price as final allocation. [DF3](../DF3/README.md)
- DF6 found that explicit FSE decisions could share across repacks while
  their complete basis and plaintext closure exceeded the available
  budget. DF8 can serialize original DEFLATE output from decisions
  without a stored plaintext dependency. [DF6](../DF6/README.md)
- DF7 stores an immutable detached predictor whose unused fields can
  be removed. Target-specific information still determines its value
  after retention changes. DF8 asks the equivalent lifetime question
  under exact DEFLATE wire identity with a different dependency type.
  [DF7](../DF7/README.md)

## Exact selection over fixed published pages

Fix one detached candidate per wire frame and its raw fallback.
Treat private packets as per-occurrence charges. Fix an immutable
layout, including whole pages and any co-resident unneeded content.
For frame i let s(i) be its raw private cost less its candidate
private cost. For detached page j let c(j) be its activation cost.
For a selected set X the net saving is the sum of s(i) over X
less the sum of c(j) over the page union. Drop nonpositive offers.

This is maximum-weight closure. Connect a source to each beneficial
frame with capacity s(i), each required frame-to-page edge with
capacity greater than the sum of all frame benefits, and each page
to a sink with capacity c(j). An optimum cut cannot cross a required
edge because the cut that selects no frames is cheaper. Its capacity
is the sum of benefits lost by using a raw frame plus the page cost
of the active candidates. The source-side frames give an optimum of
this finite model. An exhaustive implementation checks the residual
network solver on bounded generated graphs. Whole native pack
measurements include actual record deduplication, metadata layout and
allocation rounding. These can move relative to the additive model.
The cut says nothing about a different catalog, packet coder, or
layout.
