# DF14 architecture and accounting

## Ordinal locator

Each position in the ordered primary table carries a 16-bit tag
after its digest-prefix bucket. The index row on disk contains a
32-bit physical ordinal and CRC32C. The ordinal is the cumulative
row count in the generation's immutable tier/pack inventory. The
CRC binds the ordinal to all 52 bytes of the canonical pack index
entry. Lookup reuses the serving path's bounded pack descriptor
cache. It localizes the pack with cumulative row counts, validates
the canonical row, then checks all 32 digest bytes. Content and
ranges still pass the native payload verifier. Duplicate locations
retain native deterministic tier preference. Their reference rows
are resolved during open and exact duplicate locations stay resident.

Header, prefix directory, tags and pack totals are checked on open.
Primary references are checked individually before use and by page
during iteration. A failed reference or canonical row read triggers
the existing pack-index rebuild fallback. This follows the existing
tag profile's distinction between checked routing metadata at open
and checked primary rows at use time. The sidecar itself cannot authorize
namespace visibility. Pack inventory checks include the store ID,
tier, pack identity, length, timestamp, record count and index identity.
A different sidecar filename preserves compatibility with old readers
and old tools. Defaults still read the native pack indexes.

For N unique keys, D duplicate locations, and P packs, the serialized
sections are approximately 2N bytes of tags, 8(N+D) bytes of
references, 4 bytes per prefix bucket boundary, and 32P bytes of
pack totals plus header and page CRCs. Binary searches touch a
resident bucket and short tag range. Expected false tag matches
are proportional to bucket occupancy divided by 65,536 under
uniform digests. A hostile collision distribution can require
reading every candidate in one bucket. Full verification still
applies to each candidate. A typical negative needs no metadata
I/O. A positive or tag collision reads the reference and an exact
pack row, plus ordinary content reads when the request needs them.
The locator equality check has no dependency on tag uniqueness.

## External construction and lifecycle

The builder scans the canonical pack indexes, with their existing
structural and table-CRC checks, into 44-byte sorted spill rows.
It bounds in-memory sortable rows by the configured run size and
merge fan-in at 32. The writer streams compact summaries, bucket
boundaries, tags and references separately through checked pages.
The number of run descriptors and pack bindings grows with the input.
Each merge stage is sequential per run, with a small priority queue
over its readers. A shortest-run-first schedule avoids rewriting a
complete pass when a small tail crosses the maximum fan-in. The
same sorted sequence is produced for different working sets.

File fsync and an inventory recheck precede atomic adoption. Old readers
hold their original descriptor and map. A new open rejects any stale
binding and falls back to the current sealed packs. The generation
is disposable and still monolithic. A relocation may rewrite all
ordinals and seals a different inventory. The measured relocation
moves two records and quantifies full rebuild and coexistence.
Interruption before rename preserves the predecessor. A process
cut may leave its private staging paths until offline cleanup.

Classic external merge analysis separates disk runs, block buffering
and limited fan-in. Here the sorted key is full SHA plus physical row
order. The user-controlled working set limits the sort and each merge
reads a bounded number of buffered files. The experiment charges
intermediate writes and publication, including coexistence. [Aggarwal and Vitter](https://doi.org/10.1145/48529.48535)

## Alternative architectures

The exact ordered prototype front-codes digest prefixes within
restartable blocks and uses varint locations. It holds only sparse
restart keys in memory and verifies the full reconstructed key
from one checked block. It has no pack-index read at lookup.
Its measured primary index omits the duplicate vector, whose extra
locations are priced separately from the native verified inventory.
Its builder takes the existing resident index as input. Elias–Fano
represents increasing integer sequences near the information cost
of their monotone order. Sorting uniform full digests saves only a
leading prefix's worth of key entropy. For N uniform distinct keys
from a 256-bit universe, ordering costs about 256 − log₂ N + log₂ e
bits per key in the sparse regime. That is roughly 30 B per identity
at one million keys, before lookup structures or physical locations.
Arbitrary physical offsets
are not monotone in digest order, so offset compression needs a
separate physical order, a permutation, or independent metadata.
[Vigna](https://arxiv.org/abs/1206.4300)

A minimal perfect hash can map a static set to dense row numbers,
with much less routing state than a table of full digests. A query
outside that set still yields a position, so exact membership
requires reading an exact key or a separate authoritative
verification record. It also has to account for duplicate locations,
physical row permutations, and key-set replacement. The native
ordered generation avoids introducing a new static construction
dependency. [Limasset et al.](https://arxiv.org/abs/1702.03154)

The distinct compact-pack experiment retains the original physical
record order and exact stored payload. It gives the pack index the
single full digest, keeps a self-delimiting short body record, and
derives payload offsets from stored lengths. The prototype reparses
the exported index and verifies every payload through its new
offset. The layout requires a new pack format and changes how a
header recovers identity when the index is unavailable. The opposite
layout can recover identities from unchanged existing headers and
an offset checkpoint stream. It must walk interleaved body headers
to reconstruct the exact index. Those two cases price different
startup, repair and random-read costs. The native ordinal generation
leaves the recoverable 44-byte headers and canonical 52-byte indexes
intact. No mutable pack ordinal is written into a manifest, recipe,
authority body, snapshot or transfer.
