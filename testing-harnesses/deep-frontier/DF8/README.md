# DF8 detached DEFLATE decisions

DF8 tests whether independently retained DEFLATE decisions can replace
original compressed source objects. The experiment preserves the exact
compressed output, including block headers, Huffman descriptions,
extra bits, boundary phases, raw stored blocks and gzip framing.
[Preregistration](PREREGISTRATION.md) · [Literature and prior paths](LITERATURE.md) · [Frozen protocol](CONFIRMATION.md)

## Available redundancy

The typed alphabet stores literal values and exact length symbols and
extras. Numeric distance determines the unique legal distance symbol
and extra bits. Match length alone can lose the native parser's
alternate length-258 spelling, which was absent in the measured
histories and exercised exhaustively in the factoring test. Separate
match-ordinal distance tapes remove literal placeholders. Codebook
assignment and exact token choices determine output bits without
retaining LZ plaintext. The independent inflated SHA checks the
original parse. Authenticated wire-frame digests check re-emission.

On the four curl releases, short content-dependent runs showed
substantial shape recurrence. Larger phrases progressively lost both
coverage and support across the release transition. All series start
with the same shape-aligned boundaries, including the exact control.

| Nominal boundary parameter | Exact, at least two versions | Typed shape, at least two versions | Exact, all four | Typed shape, all four |
| --- | ---: | ---: | ---: | ---: |
| 32 | 72.0% | 87.8% | 24.4% | 57.5% |
| 128 | 58.6% | 72.4% | 15.0% | 33.3% |
| 512 | 38.6% | 45.9% | 7.8% | 13.2% |

Maximal literal runs of at least eight supplied 943,360 of 4,336,023
literal decisions. Most of those runs had repeated values across
versions, with relatively little absolute storage priced in their
unique packed definitions. Independently aligned distance phrases at
parameter 128 covered 3,114,738 of 5,372,473 distance decisions with
two-version support and 644,216 with four-version support.
Packing every distinct distance phrase independently still cost
7,112,958 B before any skeleton or locator. This cost is for a
particular disjoint parsing and pack codec.

The first curl pair's aligned shape regions covered 71.3% of target
decisions. In these regions, packed target distance data cost
1,879,639 B and corrections cost 39,762 B. The detached distance
witness cost 1,876,342 B. For curl 8.10.0→8.11.0, shape coverage fell
to 38.1% and the corresponding costs were 984,170 B, 142,009 B, and
981,308 B. The measured conditional model groups by logarithmic basis
distance. Its entropy is descriptive of aligned observations, with
no assumption of universal lower bounds or independent events.

## Flat definitions and shared grammar rules

The flat prototype interns exact or length/literal phrases. Distance
information can live in the target or appear as sparse corrections
to an independently addressed exact variant. The grammar prototype
repeats content-dependent grouping over the leaf names for two
levels and stores shared ordered rules. It uses the same terminal
portfolio. Both store real locator directories, private packets,
immutable grouped pages and target metadata in native ZeroS3 packs.
A digest-checked decoder reopens each pack and validates exact whole
and sparse output. The grammar's in-request navigation charges all
page reads and bounds expansion depth.

The fixed-page cut prices a compiled alternative or original raw
fallback for each frame. One shared cost covers each activated page,
including co-resident definitions. Exhaustive generated catalogs
verify the cut. Catalog and layout are fixed for this proof. Private
costs are per occurrence and do not assume physical deduplication.
The packed history includes exact records and real index and
allocation overhead. The log's free-definition price omits page and
index charges and is an optimistic model diagnostic.

At 128 boundaries, the four-curl relative and hierarchical typed
catalogs allocated 16,023,552 and 15,966,208 B with exact fixed-page
selection. Storing original raw bits for inline misses reduced both
to 14,753,792 B, with 634,720 and 656,671 B of encoded directories.
The same grammar reduced its private payload in the modeled
comparison. That did not eliminate the required terminal pages.
Removing the entire serialized index would still leave more than
twice the allocation-priced native archive cost. Local token
encoding and the selected page closure, rather than coarse
navigation alone, explain the deficit.

## Native independently shared decision pages

The compatibility lane serializes immutable decision cells as
synthetic token bitstreams. The existing relative translator decodes
them under a separate codebook and writes the target's original
codewords. Cells are addressable as a page and a bit interval under
the authenticated codebook. The source address space is virtual.
No original CDC source record is a required tape member. The native
reader still performs source entropy decoding. The experiment
isolates dependency detachment without relying on a new read
algorithm, data format or cache. Current codebook and page numbering
are scoped to a compiled cohort.

Copying maximal incumbent runs into separate detached cells incurred
overlap and location costs. Partitioning a source block into
1,024-decision cells permits different targets to reuse the same
stored cell, while charging the entire used cell. Allowing the
independently visible source **itself** to reconstruct from these
cells removes a second copy of the oldest source. It creates no
target-to-source object dependency. Source retirement can remove
source-only programs while retaining the still-referenced decision
cells. An authentic Lua detached store exported and imported through
the existing closure API, passed exact proof, exposed a real
decision page to scoped repair discovery, and deep-verified with the
prior binary.

| Curl development lane, four versions | Visible bytes | After prune bytes |
| --- | ---: | ---: |
| CDC | 16,662,528 | 4,206,592 |
| Allocation-priced archive | 6,455,296 | 5,746,688 |
| GF2 | 21,807,104 | 7,516,160 |
| Dense GF7, adjacent | 15,175,680 | 4,866,048 |
| Relative GF7, adjacent | 14,692,352 | 4,722,688 |
| Relative GF7, oldest | 7,360,512 | 5,615,616 |
| Native mixed | 7,352,320 | 5,615,616 |
| Detached content-dependent flat tape | 14,872,576 | 4,554,752 |
| Detached incumbent runs | 16,289,792 | 5,189,632 |
| Detached overlapping source cells, original source separate | 11,530,240 | 5,566,464 |
| Detached overlapping cells, original source uses same tape | 7,573,504 | 5,566,464 |

The last lane also used 4,730,880 B for the first curl pair.
Native relative oldest used 4,542,464 B and archive used 5,267,456 B.
Its measured pair 4 KiB median ranged 1.61–1.69 ms compared with
1.92–2.21 ms for relative oldest. Matched whole medians differed
little. This is the development operating point worth confirming.
Fixed-cell detachment reduces retention cost without proving a
smaller representation or a general replay advantage. Existing curl
composed predecessor replay took 178–285 ms for a diagnostic 4 KiB
read and depended on recursively producing prior compressed wire.
The detached tape accesses independent records. The GF3 384 KiB
byte-phrase lane used 16,633,856 B on curl under its native locality
bank. [Development receipts](results/) · [Composed control](../DF2/README.md)
