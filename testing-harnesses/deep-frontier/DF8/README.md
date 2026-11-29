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

## Independent eligibility and different release structure

GNU patch has far less demonstrated long-phrase recurrence than curl.
With the same 128-boundary typed projection, 150,124 of 2,098,426
decisions were covered by phrases found in multiple releases.
Only 63,603 had three-release support. More source entropy or faster
rule navigation would still leave most of this catalog target-private.
The oldest and adjacent native GF7 controls also carry substantial
original wire for their smaller reconstruction coverage.

The original GNU M4 run stopped at the existing 4,096-block limit.
Both 1.4.19 and 1.4.20 refuse at that limit. Release 1.4.18 has 4,049
blocks and parses, yet the shared detached recipe is 377,925 B after
index compression and 3,870,097 B expanded. It exceeds the
256 KiB native direct-record limit. The native wire-preserving
standalone catalog validates that pair by storing its directory in
bounded parts. The native flat tape also fit through the old index
limit. These results separate a format eligibility limit from a
lack of repetition. Within the eligible pair, 254,580 of 2,189,609
typed decisions have two-version support under the registered parse.

For the complete M4 history the actual native CDC store used
10,330,112 B and allocation-priced archive used 5,861,376 B.
All later compressed replay refusals are recorded. The final M4
mixed control was stopped after its planner context deadline
without an optimizer report, after the complete history had already
refused the detached token lanes. The preregistered gawk reserve
retains a separate long-history comparison.

### Repeated principal comparisons

The original GNU patch run and its reverse-order repeat gave identical
allocation results in all 60 native state receipts. All 30 comparable
M4 pair receipts also matched with the amended refusal routing.
Exact signed request counts include isolated first requests for each
size and the two common 22-query rounds per lane.

| History and lane | Visible (B) | Pruned (B) |
| --- | ---: | ---: |
| Patch, two, CDC | 2,326,528 | 1,220,608 |
| Patch, two, archive | 1,658,880 | 1,552,384 |
| Patch, two, relative oldest | 2,535,424 | 2,531,328 |
| Patch, two, detached flat tape | 2,777,088 | 1,478,656 |
| Patch, two, shared detached cells | 2,846,720 | 1,953,792 |
| Patch, three, CDC | 3,743,744 | 1,445,888 |
| Patch, three, archive | 2,523,136 | 2,310,144 |
| Patch, three, relative oldest | 4,333,568 | 2,932,736 |
| Patch, three, detached flat tape | 4,481,024 | 1,757,184 |
| Patch, three, shared detached cells | 4,530,176 | 1,880,064 |
| M4, two, CDC | 3,862,528 | 2,039,808 |
| M4, two, archive | 2,580,480 | 2,482,176 |
| M4, two, detached flat tape | 4,403,200 | 2,564,096 |

The mixed planner chose stock CDC for the Patch cohorts under the
read-priced policy. The more costly native detached arms could still
beat relative GF7 on retirement space, but ordinary CDC used less
space and replay work on the same pruned survivors. The measured
whole-history archive remains a separate smaller but slower point.
The M4 shared variant's latest target stayed on CDC because of the
recipe refusal. Its measured allocation includes the earlier
independently published source candidate.

### Long-history reserve

All four preregistered gawk releases fit the existing compiler limits.
At parameter 128, 7,322,414 of 14,639,904 typed decisions had
two-version support and 2,082,734 had four-version support. Both
download orders produced identical native allocation for every lane
and retention phase.

| Four gawk releases | Visible (B) | Snapshot (B) | Pruned (B) |
| --- | ---: | ---: | ---: |
| CDC | 25,239,552 | 25,243,648 | 6,291,456 |
| Archive | 9,744,384 | 9,748,480 | 9,015,296 |
| Relative GF7, oldest | 19,279,872 | 19,251,200 | 11,247,616 |
| Shared detached cells | 19,578,880 | 19,537,920 | 10,018,816 |

The detached lane costs 299,008 additional visible bytes against
relative oldest. It frees 1,228,800 B of the original relative
retirement cost. On the two warmed signed rounds it used approximately
874–925 ms of process CPU against 1,003–1,039 ms. Warm 4 KiB medians
were 0.725–0.779 ms against 1.007–1.149 ms, and whole medians were
133–135 ms against 144–150 ms. The standalone cold whole traces do
not demonstrate the same improvement. Archive remains smaller for
full-history retention and uses much more replay CPU on this host.
For a single pruned target, CDC used less space and less CPU.

Across the comparable Patch, M4 pair and gawk repeats, all 102 native
allocated-byte receipts matched. The signed traces verified 3,196
observations, apart from the extra one-order M4 baseline, publisher
integration tests and the sampled heap diagnostics.

A separate instrumented Patch trace sampled live Go heap objects at
20 ms intervals, alongside total request allocation. Across its two
mixed rounds, visible sampled peaks were up to 43.4 MB for CDC,
76.3 MB for archive, 48.0 MB for relative oldest and 43.4 MB for the
shared detached tape. Opening independently and prior allocation
leave different starting conditions. These are sampled host peaks,
with precise phase inputs and start values in the receipts.

### Block-boundary sensitivity

Allowing the nominal 128-boundary shape diagnostic to continue across
Huffman block boundaries increased M4 pair coverage from 254,580 to
263,765 decisions out of 2,189,609. On GNU patch it fell from 150,124
to 147,259 out of 2,098,426. These are alternative disjoint parses
within each gzip member, with stored blocks still breaking the
sequence. Under this particular parser, removing the artificial
restart cut did not expose a large hidden portfolio on either
confirmation lineage.

## Native decision and qualification

Retain the shared overlapping-cell compiler as a callable opt-in
capability in `zeros3.go` through `prepareDetachedDeflate`. Callers
order and price a bounded cohort and use the existing stage,
proof, publication, capability, repair and reclamation paths.
The compiler verifies input manifest sizes and hashes, observes
cancellation and checks existing representation bounds before returning
any candidate set. It emits the existing relative translation format.
On both development families it produced exactly the frozen root
and every immutable byte record across seven targets. It handled the
two M4 limits without publication. The extracted engine reproduced
the independent gawk sizes and verified exact signed output after
native reopen and retention. Isolated gawk compiler and proof
CPU were about 4.62 s and 0.61 s for all four inputs on this host.
There is no new automatic candidate-selection policy.

This is a specialized visible-history/access and retirement trade-off.
It depends on enough recurrence to reuse compact decision cells and
on reconstructing the visible anchor from those same cells. The
architecture can release complete original wire inputs without
recursively generating earlier objects. The independent results
show the continued cost of materializing explicit decisions,
private packet bytes after a release shift, and short native
block/record limits. Flat detached, standalone typed grammar, cut
selection, alternative sources and bitspan prototypes remain
isolated research controls.

## Implications for subsequent review

- **DF9** should optimize over fixed native and detached candidates
  with explicit page activation costs. A shorter private program
  can activate more physical bytes. Keep selection quality separate
  from candidate coverage, and compare short- and long-span choices
  against available raw fallbacks.
- **DF10** should separate source decoding, target emission, record
  reads and hash verification with isolated cold requests. A smaller
  warm range in this experiment still decodes synthetic source
  codewords and replays an authenticated block. High block counts
  also expose a separate index-layout limit.
- **DF11** should measure residual coding only against the complete
  retained basis. Curl's approximately 40 KB of corrections require a
  1.88 MB detached distance witness for the aligned regions. Coding a
  smaller correction stream can leave that structural cost intact.

DF8 closes with the qualified specialized engine path and the
negative results for general detached-phrase or grammar substitution.
[Native and standalone receipts](results/) · [Reproduction](REPRODUCE.md)
