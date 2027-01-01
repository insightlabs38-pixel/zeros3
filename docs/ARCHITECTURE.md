# ZeroS3 architecture

ZeroS3 is an S3-compatible object store whose logical storage model is based on
content identity rather than whole-object blobs.

This document explains the internal model and the invariants that let S3
compatibility, deduplication, snapshots, delta transfer, packed storage, and
physical tiering share one storage substrate.

For current maturity and format versions, see [../STATUS.md](../STATUS.md).

## System model

ZeroS3 has three layers:

```text
APPLICATION SURFACE
  ordinary S3                  ZeroS3-aware clients
  PUT/GET/multipart            sync/replicate/repair
            \                    /
             +------------------+
                     |
                     v
LOGICAL CONTENT LAYER
  deterministic CDC
       -> SHA-256 chunk identity
       -> immutable manifests
       -> current/history/snapshot roots
                     |
                     v
PHYSICAL STORAGE LAYER
  loose CAS or immutable pack-v1
       -> locality-aware order
       -> per-record DEFLATE (hot/warm) or restartable LZRC (cold)
       -> hot / warm / cold placement
       -> GC / repack / rebalance
```

The defining rule is that manifests describe logical chunks, not pack
locations. Physical layout can change without changing object identity or the
S3-visible object.

## Logical object model

A visible object resolves through the current namespace to an immutable
manifest:

```text
bucket/key
   |
current root
   |
manifest UUID
   |
   +-- ordered logical chunks
   +-- total length
   +-- whole-object SHA-256
   +-- ETag
   +-- content type
   +-- user metadata
```

Overwriting an object publishes a new manifest and root. Existing manifests are
never edited in place.

This immutable-root model is also reused by retained history, snapshots, forks,
and bundle export.

## Content-defined chunking

CDC v1 uses deterministic Gear/FastCDC-style boundaries:

```text
minimum: 16 KiB
target:  64 KiB
maximum: 256 KiB
```

Chunk boundaries depend on nearby content instead of fixed offsets. Local
insertions or deletions therefore tend to disturb only a bounded region before
the chunker re-synchronizes with unchanged data.

Each logical chunk is identified by:

```text
SHA-256(uncompressed logical bytes)
+ declared logical length
```

That identity is independent of compression, packing, tier placement, or
replication.

In a stream that begins as a Parquet file does, chunks also end where a column chunk starts. The chunker follows the chain of page headers
from the start of the file, one hop per page, and never needs the footer. Files that carry the same columns at other places then share them
whole. Every way in makes the same cuts: PUT, sync, multipart completion and compose. Cuts never change bytes, and no format or store
feature depends on them; `ZEROS3_INGEST_ABLATE=nopagecut` switches them off.

## Namespace authority

The CAS does not determine which objects are visible.

Current buckets, objects, and persistent multipart state are reconstructed from
an append-only checksummed visibility journal. Physical chunks or manifests may
exist without being visible through S3.

This separation is central to crash safety. A failed request may leave
unreachable immutable data, but it must not publish a partial object.

Older journal history leaves the raw log. Maintenance compresses the durable part
into immutable segments under `journal/history/`, publishes the descriptor
`journal/history.zjm` that names them by SHA-256, and only then frees the raw
bytes. Where at least a third of a range of segments is superseded, it replaces
them with one *run*: the frames of that range that still matter, in order, with
their original sequence numbers. What a newer root supersedes goes; retained
versions, open uploads and deletions whose target is older than the range stay.
Replaying runs, segments and the raw tail gives the same namespace, history and
sequences as replaying every frame. The acknowledgement never waits for this: a
commit is durable in the raw log first, and space is reclaimed later. Journal size
therefore follows what the store retains, not the number of commits.

In memory the namespace is an immutable paged table (a generation file read
through a sparse page directory and a bounded page cache) plus sorted overlays
for what changed since, merged in key order by reads and listings. A generation
published as `journal/namespace-v4.zck` is derived state bound to a journal
prefix by per-block SHA-256; every open (ordinary, shared and server) loads it
and replays only the journal suffix. A missing one falls back to full replay,
and so does one whose body is damaged but whose checked trailer binds it to
this store and journal; a foreign, contradicted or unreadable one refuses the
open (see "Journal damage" in OPERATIONS.md). A damaged page found later
fails reads explicitly instead of answering from a partial view, and maintenance
that acts on the whole root set (authority revert, migration, repair) fails
rather than proceed from an incomplete enumeration.

## Write path

The common logical write path is:

```text
request body
   |
streaming CDC
   |
   +--> object SHA-256 / ETag / request checksum
   +--> ordered logical chunk references
   +--> physical CAS publication
   |
immutable manifest
   |
journal/current-root commit
```

The final namespace commit is the logical visibility boundary.

### Loose CAS path

Small, size-unknown, and several internal transfer paths publish new chunks
through the grouped loose-CAS mechanism.

Chunks are staged, fsynced with bounded concurrency, deduplicated again before
publication, renamed into their shard directories, and made durable with the
required directory fsyncs.

Chunks can therefore become reusable before the final object commit while the
object itself remains invisible.

Publication is guarded per digest, not globally: a publisher claims each digest
before its first rename and releases the claim only after the directory entry
is durable, and a lookup that finds a file whose digest is claimed waits for
the claim. Directory fsyncs of the same directory are shared by concurrent
publishers (a caller returns only after an fsync that began after its own
rename), and shard directories are created once and trusted only after their
parent's fsync. Object-root journal frames of concurrent requests are written
and fsynced together (group commit); each request is acknowledged only after
the fsync covering its frame, in journal order, and, unless the watermark is
off, after the owner has written the new acknowledged end to
`journal/visibility.ack` (also fsynced in sync mode). That watermark lets
recovery tell an interrupted write from damaged acknowledged history. See
`testing-harnesses/z4/p1b/DURABILITY_MODEL.md`.

### Direct pack ingest

Known-size PutObject, UploadPart, and final multipart completion of at least
256 KiB can write new chunks directly into immutable hot packs (one pack per
request for objects below 64 MiB; full 64 MiB packs above). A request whose
new content is below 64 KiB (below about 8 MiB for objects of 64 MiB or more)
keeps using loose chunks, and once a store holds 200,000 packs smaller objects
use loose chunks again until `compact`/`repack` merge the small packs.
`ZEROS3_DIRECT_PACK_MIB=0` disables direct packs entirely.
Publishing the first pack raises the store format to level 2, as a 64 MiB PUT
always did.

New chunks are appended in first logical occurrence order. Full packs are
finalized, verified, durably published, and then added to the in-memory
locator. A final new-content tail below about 8 MiB is stored through the loose
CAS path instead of creating a very small pack.

Direct packs are raw by default because the online compression experiment
showed a large throughput and read-speed cost for adaptive DEFLATE. Compression
is therefore left to physical maintenance paths where appropriate.

### Small-object segments

A known-size PUT below 1 MiB (and every manifest of at most 64 KiB, whatever the
object size) no longer creates files. Its new chunks and its manifest are records
of one append-only **segment** (`segments/<seq>.seg`): the bytes of a pack-v1 file
without index and footer. Concurrent requests share one `write` and one `fsync`
(group commit; see "Commit groups"); a record becomes visible to readers only after the
`fsync` that covers it, and the journal frame, written afterwards, is still the
commit point. A manifest record is named by the SHA-256 of its exact bytes, the
digest the journal already records, so no new reference exists.

A segment seals at 32 MiB (or when `gc`, `repack`, `compact`, a tier operation or
a pack-locator rebuild needs a quiet store, and at a clean close from 8 MiB) by
appending the pack-v1 index and footer and publishing the file under
`packs/<body_sha256>.pack`: a sealed segment is an ordinary pack. Opening a store
re-hashes every record of the unsealed segment, cuts a torn tail (copied to
`tmp/seg-torn-*`) and continues appending. Format, protocol, recovery state
machine and crash model: `testing-harnesses/z4/p1c/{FORMAT,DURABILITY_MODEL}.md`.
`ZEROS3_SMALL_OBJECT_STORAGE=off` writes loose chunks and manifest files again;
segments already present stay readable. The first segment raises the store format
to level 11 (see `STATUS.md`).

### Commit groups

A leader commits every request that queued while the previous group was written, with
one barrier. Clients that wait for their reply before the next request then tend to
split in two halves that take turns, and each request sits through most of two
barriers. When a barrier takes 1 ms or longer the leader therefore looks at when requests
arrived after the last few releases, and waits for the returning ones if that saves
them at least twice the time it costs those already queued: at most half a barrier,
never more than 10 ms, and only until as many are back as were released. A lone client
and requests that arrive evenly never wait (DF147).

### Transactions

Members of a commit group share a barrier and nothing else. A *transaction* (DF188, section 16zq) is one change of many keys: consecutive journal frames of
type 14, its *parts*, each small enough for a publication unit. A row of a part is a key, the root it gets and the root it had; a moved object keeps its manifest, so
its root is written once and no manifest at all.

- **Atomicity** is a rule of reading: the rows count once the last part was read. Parts that a crash left without the rest mean nothing and stay where they are, so
  recovery cuts and undoes nothing, whatever the size.
- **One order.** It is planned and written under the commit lock, in the queue of all other commits; readers wait only while its rows go into the in-memory table.
- **Everything behind the journal** (replay, folds, receipts, reconciliation of marks, caches by cursor) is handed the ordinary records that the rows stand for.
  A fold keeps of them what it would keep of single changes. A seal does not end a segment between two parts.
- **Receipt.** The UUID of a transaction with an operation ID carries the ID's mark, and the first part holds a digest of the request and the reply.
- **Trees and volumes** (DF204, section 16zx) are not in the journal: a generation is a file that gets its name. A transaction that makes some stores them under temporary names, writes their bytes to an *intent*
  (`journal/roots-<uuid>.zrp`), and appends its frames, which hold a row with the commitment of each. That one durable frame decides. Then the files get their names and the objects their rows while nobody
  can look at either, the directories are synced without a lock, and the intent goes. An owner open that finds an intent looks in the journal, from the place that the intent names, for the transaction with
  these roots: it puts missing roots in place, or removes the intent. A read-only open that finds a decided one incomplete reports a degraded view. While an intent exists nothing is folded.
  Single publications do not pass through the journal or its lock.

### Stages

A *stage* (DF206, section 16zx3) separates preparing a change from deciding it, out of parts that the store has: the payload is ordinary objects in a bucket of its own, the expected state a
snapshot of each scope, new generations of trees and volumes are forks, and the record is an object. So whatever marks, moves, counts, verifies or repairs those needs to know nothing about stages,
and there is no store format or feature.

- **Decision.** One transaction moves the payload to its names, deletes, and replaces the record by one that says committed. The state and what the stage says of itself cannot disagree. A tree or
  volume is decided by the rename that publishes its next generation, which names the staged one as its origin; a commit that was cut off after it finds it by that.
- **Conflicts** are found under the commit lock by manifest identity, against the base: of a large catalog only the paths of the changed names are read, and before the lock is taken.
- **Reclaim** goes by the record: the bucket, the base snapshots, the forks. The runner of lifecycle rules looks at expiries and finishes what a crash cut off.

### Paged chunk lists

A flat manifest repeats every chunk row of its object, 36 bytes each, so a new root
costs time and space in proportion to the object. A long list is therefore a tree
(section 5a, DF145). The root record (`ZMF5`) holds the object's fields, the digest of
the tree's root node and the last few rows; the nodes (`ZCN1`) are ordinary CAS records.

- A leaf holds up to 256 rows of digest and length. An interior node holds, per child,
  its digest, length, rows and bytes, so an offset is found in at most tree-height reads.
- A node ends where a digest in it says so (one in 48, after at least 16 rows). The tree
  is a function of its rows alone: an edit replaces the nodes around it and their
  ancestors, and equal runs of rows are one node in any object or version.
- An append copies only the right edge. The open chunk's pieces and up to three final
  rows stay in the root record, so most small appends write no node.
- The root records the SHA-256 and MD5 chaining values after the last whole 64-byte
  block. The first append after a restart, or to a copy, reads the open chunk, continues
  both digests, and uses them only if finishing them gives the recorded object SHA-256
  and ETag. Otherwise it reads the object. A multipart object has no such state (its
  ETag is not an MD5 of its bytes) until its first append.

Readers, history, snapshots, copies and maintenance see the ordinary list. Reads fetch
the nodes under the requested range through a 16 MiB cache of verified nodes, a long
read 256 MiB of the object at a time. The nodes are live
with their manifest, also when an authoritative body serves the object. The live graph
counts them by reference, so a scheduled maintenance pass reads only the nodes that a
change made live or dead, and a scan without payload checks reads each distinct node once.
What a scheduled pass already counts (manifests, nodes, namespace pages, snapshot files) it
reads again in turn: a slice per pass, all of it within 8 passes in small stores and 64 in
large ones. Counted state keeps what it names live meanwhile, and a snapshot file that changed
is read at once. Explicit passes, `gc` and `verify` read everything. A node that
cannot be read is reference damage: deletion stops, and peer repair restores nodes before
the chunks they name. Packs with live nodes are not offloaded, so planning a read stays
local. Lists under 512 chunks (32 MiB at the target chunk size, often 50 to 85) stay flat, and
so do appended objects under 64 final chunks (4 to 11 MiB); their records are byte for
byte what they were.

### Scope catalogs

A bucket or a prefix is a scope: its live names are rows of the one namespace, under the one journal, and a snapshot is its committed root.
A snapshot of 32 or more objects is a catalog (section 16zm, DF182): a root file of some 150 bytes, `snapshots/<id>.snap` with magic `ZSCR`, over an
ordered map from key to manifest, size, ETag and content type.

- The map's nodes (`ZSN1`, about 2 KB) are ordinary CAS records, built like those of file trees. A hash of the keys decides where a node ends, so
  equal scopes have equal maps whatever their history was, in any store: `content` in a snapshot's summary is the digest of the map, `commitment` that
  of the root. A generation shares every node below which nothing changed.
- The store logs which keys of a scope were set since its last catalog (in memory, up to 4096 or a quarter of the scope, 4096 scopes). The next snapshot
  looks those up in one view of the namespace and rewrites the paths they are on. Without a log, as after a restart, the map is
  built from all rows and only its new nodes are written. The nodes are durable before the root's rename publishes the snapshot.
- Nodes are live with the snapshots that name them. The live graph counts a leaf's manifests once per live leaf, so a scheduled pass
  reads what differs between generations; a graph that follows a tier policy counts by snapshot, since a rule may name the bucket. Packs with live nodes are
  not offloaded. A damaged root or node, or counts that the map does not have, are reference damage: deletion stops, and peer repair restores nodes.
- The descriptor stays the portable form. Bundles, archives and captures carry it; it is made from the map and is byte for byte what a store without
  catalogs has. Smaller scopes, and what a catalog could not give back exactly, are stored as the descriptor.

The journal is not divided. Eight stores of one bucket each took 1.7 times the CPU of one store with eight for the same commits and a third more space, and share
nothing; what grew with a scope was its root, not its place in the common order. A state of several scopes at one moment is a capture.

### Appends

An append (PutObject at `x-amz-write-offset-bytes`, DF143) publishes a new root
whose chunks up to the last content-defined cut are those of the root it extends.
The bytes after that cut, the open chunk, are held as a few pieces. An append
writes its own bytes and joins them with earlier pieces only where that keeps the
pieces few (at most 48), so a byte is rewritten a bounded number of times, and when
its cut arrives the chunk is written once, whole. A finished chunk is therefore
exactly the chunk one PUT of the same bytes stores, and deduplicates with it.
Pieces are ordinary chunks: manifests, readers, bundles and older builds need
nothing new.

The commit accepts the new root only while the extended one is current, and does
not archive that one into history. The SHA-256 and MD5 states and the boundary
search continue from a bounded in-memory cache keyed by the root's manifest digest.
Without an entry (a restart, or an object another path wrote) the append continues the
states its paged manifest recorded, or else reads the object once, checks its SHA-256 and finds out which of its chunks are final. When
an authoritative body replaced the extended object's chunks, the append reads
through that body and stores the object whole again.

Small appends of one object (below 1 MiB) pass through its **lane** (DF147). While one
root is being published, the appends that follow it directly are collected, and the
next root holds all of them: one manifest, one journal frame, one piece. Each is
answered with its own size and ETag, as if it had been published alone, and only
after the barrier that covers it. An append may arrive before the one it follows if
it names that one; the lane then holds it until that append is applied, and refuses it
when something else took its place. An operation (X-Zeros3-Operation-Id) is the last
append of the root it shares, since that root's UUID is its receipt (DF146). Lanes exist only in memory. An append gives up its ingest
slot once its body is in memory, so slots do not bound how many share a barrier; the
bodies held that way are bounded to 64 MiB.

Each root an append publishes writes the manifest (the complete list of a short object, a
root of one or two KB for a paged one) and one journal frame. Superseded pieces and manifests go
with ordinary maintenance, and so does the journal frame of a superseded append once the history
around it is folded (above).

## Failure behavior during writes

Physical content can be published before the request's final namespace commit
without making the object visible.

If a request later fails because of a checksum mismatch, conditional conflict,
body error, or process interruption, already-published chunks or packs may
remain unreachable. They are safe to reuse and can later be reclaimed through
normal reachability-based maintenance.

ZeroS3 does not try to roll back immutable CAS content because another request
may already have reused it.

## Read path

Reads begin with the current root and immutable manifest, then resolve each
logical chunk to an available physical copy:

```text
bucket/key
   |
manifest
   |
ordered logical chunks
   |
physical locator
   |
   +--> loose hot copy
   +--> hot packed copy
   +--> warm packed copy
   +--> cold packed copy
   |
SHA-256 verification
   |
HTTP response
```

A physical location is never trusted as proof of correctness. The logical
digest is verified before bytes are accepted.

If one packed copy is corrupt and another valid copy exists, normal copy
selection can fall back to the valid copy.

## Packed CAS

Pack-v1 groups many logical chunks into one immutable file. A pack stores
record metadata, payloads, an index, and integrity information.

Pack representation remains entirely physical, so object manifests never
contain:

- pack IDs;
- offsets;
- compression codecs;
- tier names.

This makes repack, compression, locality changes, and tier moves transparent to
the logical object model.

### Locality

Offline compaction defaults to first-reference locality order instead of digest
order. Shared chunks are stored once at their first deterministic reference.

Repack and rebalance preserve relative physical order for surviving records so
routine maintenance does not discard locality.

### Coalesced reads

When consecutive manifest chunks are physically contiguous in one pack, the
reader combines them into bounded run reads. Each logical record is still
decoded and SHA-256 verified independently.

If a record in a pack fails verification, further coalesced runs from that pack
are disabled for the request and ordinary fallback selection resumes.

### Compression

Pack records support raw and DEFLATE payloads, restartable blocked records
(codec 2, DEFLATE blocks; codec 6, LZRC blocks) and pack-local dictionaries.
Adaptive compression keeps a compressed record only when it saves at least
1/16 of its logical size, block table included.

Packs written by maintenance store a record of more than 4 KiB as a
static-column block (codec 10, DF135) where that is smaller than DEFLATE: an LZ77
parse over the whole record whose literals, tokens, distances and lengths are
separate columns, each under one Huffman code. It stores about 12% less than
DEFLATE and decodes at the same speed; encoding runs at about 8 MB/s per core.
Store feature `packstatic` fences older binaries. Delta programs use the same
coder (envelope version 5 and `ZW4` records, feature `xd5`).

Records that hold arrays of numbers may take codec 11 (DF139, feature `packnum`).
The writer finds element width, alignment, byte order and channel or row distance
from the bytes, predicts each value from earlier ones of the same record and codes
the residuals in bins; decimal fractions stored as floats are coded as integers. All
steps are bijections on the bits. DEFLATE is tried first, and only records whose
sampled estimate beats it are coded. It decodes 2-4 times faster than DEFLATE.

Tables may take codec 15 (DF173, feature `packtable`), which has two forms. Rows of one
length with fields of mixed widths (lidar points, instrument records, FITS tables) are cut
into columns, each a numeric record. Lines of text (CSV, logs, flat JSON lines) are cut
into fields at a delimiter, at words or by a template, and every column is coded as what
it holds: scaled integers, codes of few strings, or strings; a column may refer to an
earlier one, or to the last row with the same key. No format is parsed, and every cell
that would not print as it was is kept as a string. Lines are stored so only where that
saves a sixteenth over a static record, since they decode at about half its speed.

Machine code may take codec 17 (DF193, feature `packcode`). The writer recognizes x86-64 and
AArch64 from the bytes, wherever a record begins and between other data; it parses no ELF,
PE or Mach-O. An x86-64 record splits each instruction into opcode bytes, displacements,
immediates and targets, one column each, with targets of calls and RIP-relative addresses made
absolute. An AArch64 record keeps its words, with BL and ADRP made absolute, and codes
literals by their place in the word. An instruction read wrongly costs bytes, never exactness.
Such records are 8-10% (AArch64) and 15-23% (x86-64) smaller than static ones and take two to
three times as long to decode.

Four or more versions of one history that differ by small edits may share one
envelope, a joint block (`ZH1`, DF138, feature `jhist1`): a tree of edits over an
outside base, their literals and operations coded together. Each version's record
names the block and the base, and a read composes the edits on its path into one
program, so it runs like a delta of depth one however long the history is. No
version needs another member's record or body. Edits of a deleted version stay in
the block until the optimizer writes it again; a new version starts as a plain
delta and joins a block when that pays for the writes and proofs.

Every record is proved before it is published: written, parsed and resolved again, its whole
output produced from the store and compared with its digest. The proofs of one operation (an
optimizer pass, an imported closure or batch, a migration, a rebase) form a proof set. The set shares
chunks it has read from the store and checked, and programs decoded from them, so a base that
many versions rest on is decoded once. It shares nothing a proof concludes, and nothing from an
encoder or a serving cache gets in. A set keeps at most 32 MiB and all sets together 64 MiB, less under a
memory limit. Beyond that, proofs decode again. The memory is returned when the operation ends.

Versions of contents of 8 MiB and more may instead form an edit stack (`ZH2`, DF154,
feature `hstack1`). A version's edits over the one before it are one segment, cut into
windows of about 8 KiB of edits, and its record names the segments from an outside base
to itself. An arrival writes its own segment and a record; no published record moves and
no content is proved again. Segments are ordinary shared pieces, so a deleted version's
stay as long as a later version is stated over them. Reads compose the edits as for a
joint block, decoding per segment only the windows their range meets. A path has at most
64 segments as planned (255 in the format); past that a version is stated over the middle
of the path. Short copies from far off are kept as literals, so a range of a deep version
reads about as much of the base as one of a shallow version.

A hot or warm pack whose records repeat one another's content carries a reference
(DF132, DF137): the repeated content once, in 64 KiB pages (codec 12), and a
context of at most 16 KiB (codec 13) that holds what the records' copy lists
themselves repeat. Records are copies and literals over both (codec 14). It is a
grammar of two levels, bounded by construction: a record needs its own bytes, the
context and the pages it copies from, and a page needs nothing else. What the pages are
built from is chosen per pack among four variants (three scales of shared
segments, with the short gaps between them) by price on a sample. Store feature
`packref2` fences older binaries.

A record takes a few KiB from three or four pages, so whole pages made its first read
dear. A reference of more than two pages therefore has an anchor (DF194): its first page
holds the 32 to 64 KiB its other pages have most in common, chosen by coverage of
8-byte strings, and the others (codec 16) are cut into units of 8 KiB. Each unit is
coded with the anchor as its history and nothing else, under codes its page declares
once, and has a digest of 16 bytes in the page's table. A copy from the anchor needs no
unit, so records prefer it, and a unit that would supply under 512 bytes is not used. A
read fetches the page, decodes the units it copies from, checks each against its digest,
and still proves the record by its SHA-256; publication and `verify -deep` prove whole
pages by the name in the index. The page cache keeps units. A page that is missed twice
is decoded to its end while the cache has room. Store feature `packref3`.
A joined pack (`packjoin1`) holds the
stored records of several packs unchanged, each part led by its own reference; it is
written only where protection sets make separate small packs dear. A pack that lost
records to deletion is trimmed the same way (DF168): one part, its live records and its reference
unchanged, which is an ordinary pack to every reader.

One reference serves one pack, so maintenance gives each family of related
content a pack of its own when it rewrites hot or warm packs (DF152). Families
are found in the bytes, from sampled 32-byte windows that records have in common;
keys play no part. A family needs 1 MiB of content; what is left stays together.
A plan for size alone (the archive profile) relies on this: a phrase several kept
chunks hold is paid once, so a near copy stays whole where its family's pack makes
it cheaper than a delta. Plans with a read price keep pricing chunks alone.


Cold packs of a store with a remote use LZRC
(DF23): an LZ77 coder with adaptive binary range coding, context-modelled
literals, repeat distances and an optimal parse, in 64 KiB restartable blocks
primed by a pack dictionary whose own LZRC decode gives the blocks their
starting model (codec 7). It stores 10-35% less than DEFLATE on non-random
data but decodes at 25-90 MB/s per core instead of about 500. Without a remote,
new cold packs are coded like the others: LZRC would save another 7% there for four
times the encoding work and three times the CPU of a whole read. A pack that
holds LZRC records keeps them when it is rewritten. Store feature `packlzrc`
fences older binaries.

Compression changes physical bytes only; logical chunk identity and manifests
remain unchanged.

## Physical locator

Packed chunk lookup is reconstructed from immutable pack indexes at store open.
The locator is a compact sorted structure with prefix narrowing rather than a
large Go map entry per digest.

It can represent duplicate physical copies and tier identity. Correctness still
comes from the logical digest check, so the locator is reconstructible
performance metadata rather than a source of truth.

A resident record costs about 55 bytes. Past 131072 of them (DF169) the oldest
move to *runs*, derived files in `locator/`: per record an 8-byte reference to
its entry in the pack's own index, where the full digest and the location are,
and a 2-byte fingerprint. Only fingerprints, bucket bounds and pack
descriptors, about 2.5 bytes a record, stay resident. A digest that matches no
fingerprint is certainly absent; one that matches is compared with the entry in
full, and the entry with the check the reference holds, so a run never decides
an answer. Pack indexes are mapped, and unmapped when their pack is removed or
replaced. An open reads the runs instead of every pack index. A missing,
damaged or older run is derived again from the pack indexes. If a pack's index
is damaged while a run covers it, its entries are restored from the record
headers as far as the run's checks prove them, and online repair is told.

Durably renamed packs are safe even if the process stops before the runtime
locator is updated; the next open discovers them from the pack roots.

## Roots and reachability

ZeroS3 derives liveness from authoritative roots instead of maintaining a
persistent chunk refcount database.

Current root categories include:

- visible objects;
- retained history;
- active multipart uploads;
- immutable snapshots;
- volume and file tree generations (below).

The common reachability scan is reused by verification, GC, packed live/dead
accounting, tier policy, rebalance, and structural inspection.

A scan holds little for each root (DF189). It first writes the roots to a log in memory,
each as what its key differs in from the key before it, and reads the log again to judge
them, when an issue needs its subject. Each distinct manifest is entered once, with UUID
and digest, and each live digest once with its length. The live graph of scheduled
maintenance is these same tables with a count beside every entry, so building it copies
nothing; a manifest UUID has a count of its own only where it differs from its manifest's.
What was written while the graph was built is live for that pass and counted by the next.
All of it is process memory: nothing about liveness is stored, and a restart scans again.

`usage` (DF185) runs the same scan with a set of owners in place of the mark: a
manifest, map node, list node or body passes its owners on to what it names, and
each is still visited once. Sets are interned, so a record costs four bytes and
the shares follow from one pass over the distinct sets. Records are then priced
where they lie, and every other allocated byte of the directory gets a line, so
the report adds up to what the file system says. There is no ledger: nothing is
stored, no commit pays for it, and no collection consults it.

If an authoritative root cannot be interpreted safely, destructive GC fails
closed rather than guessing that referenced content is dead.

An optional representation root (next section) is part of its manifest's root:
the components it names are marked live through the same scan, and a root that
cannot be read or that names missing state is a missing/corrupt issue that
blocks destructive maintenance until it is repaired or retired.

## Optional structured representations

Status: experimental, default off (`zeros3 serve -representations off|shadow|prefer`).

A representation is an optional, immutable description of how to rebuild an
object's exact bytes from SHA-256-addressed components instead of CDC chunks.
It never replaces the ordinary object:

```text
bucket/key -> journal -> immutable manifest -> ordinary CDC chunks      (authoritative)
                              |
                              +-> optional representation root (per manifest UUID)
                                      -> representation object (DAG of child objects)
                                      -> components (ordinary CAS chunks)
```

- The **journal remains the only namespace visibility boundary.** A root is
  metadata attached to an immutable manifest and can exist before the namespace
  commit (it is then an invisible orphan) without making anything visible.
  Publishing or retiring a root creates no journal record and no object version.
- **Identity.** Object SHA, representation SHA (SHA-256 of the serialized
  representation, format `ZS3R` v1), component SHA (SHA-256 of exact bytes) and
  format-native identity (CID, Merkle hash) stay distinct. Native identities are
  lookup hints; ZeroS3 SHA-256 is the truth.
- **Kinds** (a finite in-code switch, numbering fixed): 1 Concat (tar), 2 CAR,
  3 SQLite page tree, 5 Merkle snapshot. 4 (Git), 6 (Gzip) and 7 (Zstd) are
  reserved and fail as unsupported. A parent may point at a child representation
  by digest (DERIVED members, with prefix and zero-suffix framing); children are
  shared through ordinary content addressing, never reference counted.
- **Components.** A component of at most 256 KiB is one ordinary CAS chunk whose
  digest is the component SHA-256. A larger one is *virtual*: a flat descriptor
  of ordinary CDC chunks stored in the root file, so every root is independently
  readable and `compact` can pack everything.
- **Root file** `store/representations/roots/<manifest-uuid>.root` (`ZS3T` v1,
  CRC32C): manifest UUID, object SHA-256 and size, representation SHA, virtual
  component descriptors. It is written through tmp, fsync, rename and directory
  fsync, and is immutable. It is optional acceleration metadata: if it is absent,
  stale or unreadable the object is served by CDC exactly as before.
- **Liveness** follows the manifest: current, retained-history and snapshot
  roots keep their representation closure alive; the closure joins the common
  reachability scan. The native catalog is a derived, rebuildable accelerator and
  never keeps anything alive. A root whose manifest no live root names is garbage
  that `gc -apply` removes together with representation-only chunks.
- **Creation** is opt-in, deterministic and best-effort: after the CDC manifest is
  published and before the namespace commit the object is analysed (bounded work,
  bounded memory, content sniffing only), its components are written, the
  representation is reconstructed through the production decoder and compared with
  the object's SHA-256 and size, and only then is the root published. Any failure
  falls back to the plain CDC object; a PUT never fails because of it.
- **Build policy** (`-representation-build inline|deferred`, default `inline`).
  Inline is the behaviour above: the representation exists when the PUT is
  acknowledged. `deferred` acknowledges after the authoritative commit and builds
  on a bounded pool of background workers (`-representation-workers`,
  `-representation-queue`): identical publication rules, but the object is read
  through CDC until its root appears, identical content is built once and its root
  cloned, a full queue skips the build rather than blocking, workers yield to
  requests in flight (never longer than 5 s), and unfinished work is abandoned at
  shutdown (the queue is memory only; staged components are ordinary unreferenced
  content for `gc`). Components of a small object share the active segment's
  group commit; larger ones go to packs, exactly like the object's own chunks.
  See `testing-harnesses/z4/p4/DEFERRED_CONSTRUCTION.md`.
- **Reads** (`prefer`): ranges of SQLite pages, CAR sections and stored tar members
  may be served from the representation; a whole GET always uses CDC (whole
  structural reconstruction was slower than CDC for every measured kind). Everything
  is verified per component, and any failure before the first byte falls back to CDC
  in the same request. `shadow` keeps reads on CDC. Parsed roots and representation
  objects are cached across requests (immutable, content-addressed; a root is
  re-read when its file changes); every data chunk a read touches is still read and
  SHA-256 verified, and deep verification never uses the cache.
- **Store format 6** is raised just before the first root is published. Portable
  bundles (`ZS3BNDL1`/`ZS3DLTA1`) and the ZeroS3-native protocol are unchanged and
  carry only the authoritative CDC state; representations are local and can be
  rebuilt later.

## History, snapshots, and forks

### Retained history

Overwrites and deletes can retain the previous object root. History supports
zero-copy restore and explicit pruning.

Pruning retires logical roots; GC and repack handle physical reclamation separately.

A bucket can show its history to S3 clients as object versions (`PutBucketVersioning`, section 16zs). A version's ID is the UUID of its manifest:
the object has it from its PUT on, its retained row keeps it, and it stays if a delete makes the version current again. A row whose ID is its manifest's is
a version for S3; rows with an ID of their own are not. A delete marker is a row too, of an empty object with a manifest and content type of its own, so folds, marks,
archives and accounting need to know nothing of it. Deleting a version is a prune frame, with a PUT frame of the version below where that becomes current,
in one commit group.

A bucket's lifecycle rules (section 16zs2, DF203) are a field of its record, as versioning is. A pass looks for what is due in views of the namespace, without locks, from the times in IDs
and rows; each candidate is decided again under the commit lock from the state and rules of that moment, and goes by an ordinary DELETE, prune or abort frame. So a pass has no state to recover: cut off, it was a shorter one.
Ages end at midnights, so between two of them there is nothing to look for.

A change feed (section 16zs3, DF224) reads the journal and nothing else, from a cursor up to the end that commitMu last let go, which is always a commit
group's end: what it serves is durable and applied. Changes are named by the sequence of the frame that decided them and their place in it, never by an offset:
the cursor's offset is a hint, checked with the store's ID, the digest of the first frame and the CRC of the frame before. A transaction's changes share its last
part's sequence; a page inside one finds the part it continues from by the parts' heads, so a large transaction is read once, not once per page. A fold keeps a run's
net effect only, so the feed begins after the newest run: older cursors are refused, and a snapshot taken under commitMu from views of the namespace starts a
consumer again at one commit. `-changes-keep` keeps segments that end within that many bytes of the journal's end out of folds. Owners' feeds tell buckets
of one name apart by the records of their creation and deletion, read once from the oldest retained commit and extended as the journal grows.

Transitions of lifecycle rules (DF241) are not passes: they are tiers. The tier policy that a mark, a rebuilt live graph and a full scan
resolve (section 13f) also holds each bucket's transition rules and the UTC midnight of the moment it is asked, and the resolver is
told a root's age (its manifest's time, or the time a retained version was retained, which the scan's root log keeps for history
roots) and size, so that the colder of the file's rule and a due transition wins, chunk by chunk, hottest first as always. Between
two midnights the policy is the same one, so the graph is not rebuilt; `tier rebalance` and maintenance move what changed.

Generations of volumes, trees and record collections end by rules too (section 16zs4, DF241). The rules are a file beside the
store, outside every root and frame, so nothing older reads them and nothing is lost if they are deleted. A plan decides every
generation from the rule of its root (the most specific) and the time the next one was published, names every hold that keeps a
due one (captures, capsules, views and readers, branch bases, pools: the sets that retention consults), and measures what ending
the plan's generations releases with the usage scan's exclusive bytes, each generation an owner of its own. A run removes, oldest
first and through the same retention as `retain`, only what a plan names and the rules still end at that moment, with its
commitment unchanged; it is bounded by -max, and since every removal is complete by itself, an interrupted run is a shorter one.

### Snapshots

A snapshot captures immutable object roots for a bucket/prefix by copying
metadata references rather than payload.

Snapshots remain independent GC roots and can later be restored, inspected,
diffed, or exported as portable bundles.

`snapshot export` writes a snapshot as a directory and `snapshot cat` reads
ranges of one entry (section 15l). Keys are not paths: strict mode refuses a
snapshot with any key that cannot be a file, and `-catalog` keeps those keys as
opaque files next to a catalog of every key, digest and ETag.

An open view pins its snapshot: deletion is refused until it closes, and reads
register with maintenance one window at a time, so packs can be rewritten under a
view. A set of bundle files can stand in for a store (section 15m): chunks,
manifests, descriptors and volume roots are then looked up in the bundles, and
the same readers and exports run on them without an import.

An archive (section 15n) is such a file for many roots at once. Its records
(chunks, map nodes, manifests, volume and tree roots) are shared by all of them
and coded a megabyte at a time. Beside them a JSON catalog says which records make up
which file, so that a reader needs none of the store's formats. Planning the roots is one
function: writing runs it on a store, verification on the archive itself to
compare, and an import to learn what the chosen roots need.

A history (section 15n2) is the root for what no immutable root names: a scope's retained versions,
beside a snapshot of its objects at the same instant. An import repeats each key's past in ordinary
PUT and DELETE frames that carry the versions with their IDs, times and reasons, so a store needs no
feature for it. Every frame leaves a state the key really had; an import therefore goes on after an
interruption, or from a later archive, by comparing. While a server writes one, no maintenance pass starts.

A running server takes bundles, archives and histories (section 16zr, DF191) by what moves roots between servers: the open files are a source without a
socket, the server names what it lacks, and a root is published by the request that finds all of it. A history is committed in ordinary frames, the chain of a
key in one group, while the scope is closed to other writers at the commit point (`Store.restoring`); its budgets are reserved before the first frame. No format changed.

### Forks

A fork republishes an existing namespace into another namespace in the same
store. Because the CAS is shared, existing payload does not need to be copied.

After publication, the destination is an ordinary independent namespace rather
than a permanently linked child.

## Sparse volumes

A volume (section 16z, DF140) is a mutable sparse byte array with immutable
generations. It is not an S3 object: it has a UUID, no key, no ETag and no flat
SHA-256, and no API lists it. `volume export-object` makes an ordinary object
from its bytes when one is wanted.

- **Blocks** (4 KiB by default) are data, an explicit zero, or a hole; both of
  the latter read as zeros. Data lies in ordinary CAS chunks, which share packs,
  compression, tiers and deduplication with everything else.
- **Extents** (DF148). A long write is stored as chunks of up to 64 KiB, a
  scattered block as one of its own. The map names a block range and the part of
  a chunk that holds it, so overwriting some blocks of an extent copies nothing.
  Extents end where the content of a block says so, and after a block that ends
  in zeros, without these: that is how a file ends inside an image. A small file
  (up to 16 KiB) in an image is therefore usually the same chunk as an object with
  its bytes. Larger files are not shared between the two: object chunks end at any
  byte, extents at blocks.
- **Freeing extents.** A chunk is live while a generation maps any part of it. When
  a fold leaves at most a quarter of an extent mapped, that rest is stored
  again; `volume compact` does it for a whole volume with a threshold of choice.
- **Map.** A tree of immutable nodes, each a CAS chunk. A node holds the rows of
  its span while they are few, else it names 64 children (by default). A small
  change to a node is stored as a patch that names the full node, so scattered
  writes do not rewrite whole nodes. What a patch replaced in its base is not live
  through it.
- **Overlay.** Small commits append their changed rows as sorted runs, merged
  by size, so a commit writes in proportion to what it changed and not to the
  volume. The rows are folded into the tree when that is cheap. When 4096 have
  gathered, each commit folds the densest quarter until there is room, so a
  reader holds a bounded number of rows and no commit pays for all of them.
- **Root.** `volumes/<uuid>/<generation>.zvr`, about 300 bytes, names the tree
  and the runs and carries the size, geometry, and the parent's and the fork
  origin's commitments. Its SHA-256, the generation's commitment, identifies
  this representation, not the volume's bytes. Publishing it by rename, after
  everything it names is durable, is the only commit point.
- **Lifetime.** Every generation is a root until it is deleted. The live graph
  counts map nodes by reference, so a maintenance pass reads only the nodes
  that a commit or a deletion changed, and re-reads about 2048 others in turn
  (their counts keep what they name live meanwhile; `verify` and explicit passes
  read all). An unreadable root or node blocks all
  deletion. Open readers pin their generation; blocks that a writer has stored
  but not committed are live until it commits or closes.

A generation may carry a **note** (DF176): a small JSON object given when it is published, part of the root
and of its commitment, so bundles, archives, transfers and forks keep it. `VolumeChanges` compares two generations
by the map nodes they do not share, and `Clone` maps ranges of any generation into a volume being
written; neither reads content. The first note adds the store feature `volnotes`.

The first volume adds the store feature `volumes`, and the first generation with
extents `volextents`; older binaries refuse both. Volumes written before extents
stay as they are until their next commit, which may patch their nodes.

### Online volumes

While a server runs, a volume's writer is a session (section 16z2, DF149). It keeps apart what
is **visible** (every edit that returned, to the session's reads), **durable** (every edit
up to the last flush), **committed** (generations, which is all that others can read) and
**retained** (generations that were published).

- **Layers.** Edits of any alignment go to a layer in memory, 16 MiB at most, over the head
  generation. A full layer is frozen and committed by a background checkpoint while edits go on in a
  new one, so a session holds two at most. Reads take staged blocks under a lock and the rest from the
  immutable generation without it.
- **Flush log.** `volumes/<uuid>/<generation>.zvl` holds what was flushed after that generation:
  one record per flush with the changed blocks, and one data sync. The file is reused, so
  that most records overwrite blocks that the file system has already allocated. A block that is
  rewritten between checkpoints reaches the chunk store once. Flushes of 4 MiB or more commit directly.
- **Checkpoints** are generations of the engine's own. The next log lists them, and each is deleted when
  the next one exists, unless a reader holds it. The log of the next generation is
  made before the checkpoint commits, so flushes do not wait for it.
- **Recovery.** Any writer's open, the offline CLI's too, replays the head's log, finishes a checkpoint
  that a crash interrupted, and replays the log after it. An unreadable record with later valid
  ones is damage and refuses the open; at the end of the log it is an unfinished flush.
- **Lifetime.** The log names no chunk, so collection ignores it. Closing the store closes the sessions,
  which publishes what they hold. Handles, their time to live and limits belong to the server.

`VolumeDevice` is the interface for a block protocol adapter: `Info`, `ReadAt`, `WriteAt`,
`WriteZeroes`, `Discard`, `Flush`, `Extents`, `Close`. `VolumeSession` and
`VolumeReader.Device()` implement it. The first log adds the store feature `volumelog`.

**NBD** (section 16z3, DF160) is such an adapter and touches nothing persistent. The protocol engine sees
only `VolumeDevice` and has two backends: the store in its own process (`serve -nbd`), where it holds the same
handles as native clients, and a server's volume API (`zeros3 nbd`). Connections to a writable volume share one
session, so FLUSH from one covers what was answered on another. Payloads are cut into pieces of 1 MiB, of which
a connection has 8 MiB in work. The remote backend never repeats an edit: one without an answer
may still arrive after a later one, so it ends the device.

**Disks outside the store** (section 16zy, DF209). Whoever holds a generation as a raw file can go to another one by the difference of the two maps, which the client reads itself, nodes
proved by digest from the commitments down; forks share nodes as generations do, so the base may be one of another volume. That a file still is its base is a fact about the file: a receipt beside it has the generation's commitment and the
file's inode, size and times, and without that proof the file is compared by digests or left alone. New chunks are collected in a log, then a durable receipt lists the edits, then they are put in place: a crash leaves the old disk,
or one that the next run completes without the source. No format of the store and no store feature is new. A range that two maps state differently is a change of representation; `exact` reads both sides for the change of bytes. The same ranges go to other programs in
their own terms: as `qemu:dirty-bitmap:GENERATION` over NBD and as RBD's diff stream.

### Volumes and other features

Snapshots, snapshot bundles, `replicate`, `sync` and `fork` work on object
namespaces and do not include volumes. Store-directory copies, managed
backups, `verify`, `gc`, `repack`, tiers and `repair` do; `volume
bundle-export` carries single generations.

### Disk images

`zeros3 image` (section 16zg, DF176) reads qcow2 and raw images and publishes their states, backing files and internal
snapshots included, as generations of one volume.

- **A state is identified** by its image's tables and, where a file may be written in place, by size and time
  of the file. The note of its generation says which state it is and how consistent somebody declared it.
- **Only declared changes are read:** clusters that two tables of one file map alike are the same bytes, and what an overlay
  does not allocate is its backing file's. What happened to the volume since the state was captured comes from `VolumeChanges`.
- **The image file itself** can be kept beside its states, as a volume of its own that needs no other. It holds the file,
  mostly cloned from the states, but not the compressed clusters that zlib with qemu's parameters makes again from their
  content: these are left out, and their content lies behind the file, shared with the states. The file's own tables
  say where, and its SHA-256 proves a restore.

## File trees

A file tree (section 16za, DF150) is a writable directory tree with immutable
generations. It is neither a bucket nor a view of one: names are entries that
point to inode numbers, and no path is an object key.

- **Map.** One ordered map per tree holds inode rows, directory entries and
  file extents, keyed by inode number, as a Btrfs subvolume does. A rename
  changes two rows, whatever is below; a file keeps its number through renames,
  hard links and rewrites, and numbers are never used twice.
- **Nodes** are CAS chunks. A hash of the keys decides where a node ends, so
  equal maps have equal trees. Small commits add sorted overlay runs, merged by
  size and folded into the tree when that is cheap, past 128 KiB, or once
  they have replaced 16 MiB of file data.
- **File data** is cut by the chunker of objects: a file written in order has the
  chunks of a PUT of its bytes and shares them. An overwrite adds an extent and
  leaves parts of old chunks in use; small neighbours are joined, and what is
  left of a chunk is written again when it is at most a quarter. Files up to
  2 KiB live in the map.
- **Root.** `filetrees/<uuid>/<generation>.zft`. Publication, commitments,
  forks, retention, readers and the live graph are those of volumes.
- **Writer.** One per tree. All its operations act on one working state;
  a commit publishes everything done so far. There is no durability per file.
  An unlinked file with open handles leaves the map at once, and its chunks
  stay live until the last handle closes.

- **Special files and extended attributes** (DF197). Devices, FIFOs and sockets are inode types; an attribute is a row of its inode with the name
  and the bytes the host gives, so ACLs and file capabilities are among them. Nothing here enforces any of it.

The first tree adds the store feature `filetrees`, which older binaries refuse. The first special file or extended attribute of
a tree gives its roots version 3 from then on and the store the feature `treemeta`; other trees are written as before.

**Branches** (section 16za2, DF208). A fork is a branch of a tree. `tree merge` brings what one branch did into another one, by a three-way comparison with the newest generation that both include.

- *Which file is which* follows from inode numbers, not from paths or contents. A fork goes on numbering at a random distance of at least 2^40 from its origin, so branches never give one number to two
  files, and a merge keeps all numbers. What was renamed is known as such, whatever was written to it. Only of a directory, or of an equal file, that was removed and made again under its name is it assumed that it is the same.
- *What a tree includes* its root says: its own line, its origin (the last generation taken from another tree) and, from version 4 on, the newest generation taken of each further tree, at most 40. The base is
  found from the heads alone, though intermediate generations are gone; it must be there itself, or as generation 1 of a fork of it. Where that is not certain, the merge is refused and says why.
- *Changes* are found by the nodes that two maps do not share, so a merge costs what the branches did. A fact that one side changed is taken, equal changes are one, the later time wins, and everything else is a
  conflict that is listed and changes nothing: both wrote one file, one name for two things, two names for one file, a change of what the other one removed, something put into a removed directory, directories below each other.
  The bytes of files are never merged. The caller can say for single conflicts or all of them whose changes count.
- *The result* is the next generation, with the map of the branch if the tree itself had not changed, else with the rows that differ. Chunks are named again, not copied. It can be a part of a transaction.

The first root that takes a generation of another tree over one of its own has version 4 and gives the store the feature `treemerge`. Forks alone are written as before.

**On a running server** (section 16zv, DF197) a client changes a tree by batches. A batch is a list of the writer's own operations and becomes one
generation or nothing. Content travels before it, as chunks that the server says it lacks; the batch names them, and the server looks up and
pins every one before it changes anything. A batch without a condition is applied to whatever the head is, so clients queue and none is lost. No session is
kept between requests. To sync a directory, the client reads the head's map, keeps its nodes in a file for the next time, and runs the
same comparison on that copy as an offline sync runs on the store; what it does to the copy is the batch.

**Composition** (section 16zu, DF199) makes files, directories and parts of volumes out of what other roots hold. Its sources are resolved once and held
like those of a composed object. Where an object ingests the bytes, a tree or volume takes rows that name the same chunks, as a clone, `copy_file_range` or an imported object
does, so roots share content without knowing of each other. Pieces too short to be worth a whole chunk, and content without chunks of its own, are copied.

**Derivations** (section 16zu2, DF238) make a tree out of immutable inputs by a recipe that is data: inputs are tree generations or the objects below a prefix, and each step copies or unpacks
(tar, gzip, bzip2, zip) the files that its patterns select. Nothing runs that the recipe could name. A unit is one selected file of one step, keyed by operator version, parameters and the file's
SHA-256, and the record of a run lists every unit's key, place and outcome. A derivation is a series of captures, so its records keep their input generations, the snapshot of the prefix and the
output generation from retention, and `prune` ends that. The next run starts from the last output: units with the same key at the same place are untouched, keys found in any kept record are copied
by naming chunks, zip members are reused by the SHA-256 of their compressed bytes, and only the rest is decoded; uncompressed tar members and stored zip members name the input's chunks. The output is a function
of recipe and inputs alone (directories that no archive names are 0755, time 0), conflicts and unsafe members publish nothing, and `verify` decodes the recorded inputs again and compares every entry.
Branches use the same kind of dependency: retention keeps the newest common generation of a tree and a tree that took from it, while both exist.

**Patches** (section 16zz, DF210) carry a difference between stores, and between kinds of roots, without any identity but that of bytes. Two contents are compared by their rows: first at equal places, then
the rest by digest, so equal chunks and shared holes are never read, in whatever form the store has them. What the target lacks is matched against what it took from no place of the base. The result is written as VCDIFF: windows that are made
independently of each other, in memory that does not grow with the contents. Applying is a composition whose ranges are decoded as they are needed; a chunk of the base is named by the new root, and a range that is in its place
already is skipped. The patch is a file of its own and never part of the store: nothing on disk refers to one, and it refers to nothing but a base of a stated size and SHA-256.

**Mounts** (section 16zb, DF161) answer the kernel's FUSE protocol from a
generation, from a tree's writer or from a snapshot view. They store nothing of
their own. The kernel's node numbers are the tree's inode numbers, so there is
no table of paths or nodes. Pinned sources never change and a writable tree has
no other writer, so the kernel may cache names, attributes and pages without
asking again. A short read of a pinned file also gives the kernel the rest of
the chunks it had to prove. `fsync` is a commit of the tree.

### Woven extents and checkpoint groups

An extent of a tree can also be **woven** (section 16zc, DF162): strided runs of
stored chunks. Its row lists source ranges, which joined are S, and lanes of
(run, stride, start); row i of the pattern is, for each lane in turn, `run` bytes
of S from `start + i * stride`. One lane takes a rank's columns out of a whole
matrix, a lane per rank puts them together again. The row names chunks, never
another file or generation, so roots, bundles, archives, gc and repair treat it as
an extent with several chunks. The first one adds the store feature
`treeweave` and gives the tree roots of version 2; trees without one are written
as before. In an archive it is a `"w"` row and the archive feature `woven`.

Only `zeros3 checkpoint save` makes woven extents. It stores a directory of model files
as one generation, exactly. What the files declare (Safetensors headers and
indexes, `.metadata` of PyTorch distributed checkpoints, the pickles in
torch.save files, all read as data) tells whether the group is complete and where equal
bytes might already be. Each candidate is read back and compared with the file
before it becomes a reference, so a wrong declaration costs time and never a byte.

A generation is read from afar in three ways (section 16zi, DF178). Under the bucket name `tree-UUID-GENERATION` the S3 handlers
serve its files. `/_zeros3/v1/checkpoint` cuts boxes out of its tensors. `restoreTree` makes a host directory: the client
walks the map from the root, as a transfer does, and so has the digest of every chunk. It then reads maps
backwards. The extents of files the host has say which bytes of which chunk lie where, woven ones included, so the ranks of
one layout together give back whole chunks, whose digests prove them. What is found so is not fetched, and a file whose extents are
all proved is linked. None of this has a format, a store feature or stored state.

A **group** (section 16zi2, DF216) is one plan for many consumers of a generation. Their boxes are turned into the ranges of stored
files they read; the ranges of all consumers are joined where they overlap and cut where the reader's 4 MiB windows end, into read
units. A unit is read and proved once through the ordinary reader and copied out by every piece that needs it; units of files that
weave the same chunks are read in one pass over those chunks. Units are read ahead in the order of first need (priority, then place in
the output), at most 32 MiB before a consumer and within the group's buffer. When the buffer is full the unit whose next use is
furthest away is let go, and whoever still needs it reads it again: a slow consumer costs reads, never the others' progress. Groups live in
memory, hold a reader on their generation, and have no format.

### Build caches

A build cache (section 16zf, DF175) is a tree laid out as the go command lays out
its cache directory: `xx/<action>-a` names an output, `xx/<output>-d` holds it.
Three identities stay apart. An **action** is the key of a build step, a claim of
whoever ran it. An **output** is named by the SHA-256 of its bytes and proven by
them. The **generation** is what makes the cache whole: it offers an action only
if its output is there. No format and no store feature is new, so a generation
exported or mounted is a cache for a go command without ZeroS3.

`/_zeros3/v1/gocache` gives the index of one generation and merges what one build
used into the head. A commit names outputs by chunk lists; the server answers with
the chunks it lacks, reads every new output back, compares it with its ID and
publishes one generation. Commits of concurrent builds are applied one after the
other to whatever the head then is, so none is lost and none waits for a build.

Chunks that arrive as DEFLATE over the native stream are stored in packs as they
came, and a client that says it is behind a slow link gets such records as
they are stored. Each is decoded and compared with its digest on the way.

### Action caches

An action cache (section 16zf2, DF221) holds REAPI's two kinds of names apart: blobs under the SHA-256 and length of their bytes (`cas/xx/HASH`), and results
under the digest of an action (`ac/xx/KEY`), a claim of whoever ran it. A result is an ActionResult kept as sent; the server reads in it the digests of output
files, standard output and error, and of output directories, whose Tree (or root Directory) blobs it reads to find their files. A generation publishes a result only
together with that whole closure, and a lookup checks it again, so a result never leads to a missing blob; a trim removes a blob only with the last result that
names it. A commit merges into the head under the tree's writer, so writers on many hosts need no retry; a second result for an action stays out unless
it differs only in execution metadata. No format, store feature or root kind is new. `zeros3 actions serve` speaks Bazel's HTTP protocol and cuts archives at
their members, so that a static library and its object files share chunks.

### Container images

A registry (section 16zt, DF198) is a tree: `oci-layout` and `index.json` of the OCI image layout, `blobs/sha256/` with manifests,
configurations and layers kept as they came, `zeros3/layers/DIFFID.tar` with uncompressed layers, and `zeros3/replay/HEX`, a recipe from which the
compressed blob follows (section 16d2). A blob's digest, a layer's DiffID and the digest of a derived manifest name three different things
and are never answered for one another.

The cuts of a layer lie at its files. A file of 16 KiB and more is cut by itself, smaller ones form groups that end after a file
whose digest says so, and headers with tiny files have chunks of their own; the extents of the layer's file put them in order, so it reads
as the tar file it is. The client analyzes and cuts. It uses a recipe only after rebuilding the blob with it. The server's one operation is a
commit of files that name their SHA-256: it reads each back before it publishes a generation. Conversion is a second commit after
the push, and what is left to convert follows from the tree. No format and no store feature is new.

Artifact graphs (DF220) follow from the manifests alone: a manifest's `subject` makes it a referrer, found by the referrers API with the
descriptor the specification gives it, and nothing else is recorded, so registries of DF198 answer too. Retention reads the same edges: `prune`
keeps referrers of what stays, again and again, and a manifest that goes takes its untagged referrers with it. A registry of one owner keeps the
rule of section 16zn that content is never told or given by digest: the server answers for chunks the owner has had, which it learns from the
tree and from what the owner sends. A host that rebuilds a compressed blob keeps the result among the content it has seen, so a digest is
rebuilt once there, not once per request.

### Captures

A capture (section 16zj, DF179) names roots of several kinds that were seen at one instant. Two locks make the instant: sessions of volumes in
use hold still while their layers are frozen, and under the locks for the publication of roots and for the namespace the heads and the buckets are read. Storing comes after. The record
is `capture.json` in a generation of a small file tree, so there is no format, feature or root kind for it. It is published last and names its
members by commitment. Members keep their own lifetimes; a generation that a mount or a session made for itself is taken over when a capture names it.

### Tables

A table (section 16zz2, DF212) is a file tree whose content is a set of Parquet files and Iceberg metadata, format version 2. One generation of the tree is one commit of the catalog, so there is no second authority:
the root's commitment proves metadata and files, and readers, retention, owners, transfers and collection see an ordinary tree. The addresses in the metadata are the tree's S3 name, so what the store relies on is what other engines read.
All retained snapshots are in the newest generation. Files hold chunks of the objects they came from.

Manifests are the leaves of a two-level tree, sorted by partition and age and bounded in size (64 KiB before compression). A change writes the leaves it touches, the list and the metadata file; all other leaves are named again.
Partitions are proven from footers. Columns are matched by field number, or by name through a mapping that the table keeps; a name that old files may mean differently cannot come back.
Changes are planned while the tree's writer is held, on the head that they follow. The REST catalog turns the commit of another engine into such a change: it compares manifests, takes the files over by reference and keeps the snapshot's identity.
Row-level deletes (DF242) are files in leaves of their own, by the same rules. What a delete names is proven when it comes: a position file names live data files of one partition, so a fork or an import can write those names anew and a
removal can take what names the removed file alone; equality deletes are proven to have their columns. A data file keeps the sequence number its writer gave, since that decides which deletes apply. Plans, checks and selections
apply Iceberg's rules; a selection writes a row group with deleted rows anew, plain and uncompressed, and leaves the others as ranges of their source.

### Arrays

An array collection (section 16zz3, DF217) is a Zarr hierarchy, format 3, kept as a file tree: zarr.json files and chunks under their keys. One generation is one version of every node, proven by the root's commitment, and
readers of Zarr read it under the tree's S3 name with ranges for the pieces of shards. There is no store feature, root kind or journal record. A chunk has two identities: the raw one of its bytes, which the tree keeps, and a
logical one, the elements inside the array in C order and little endian, bit for bit; comparisons and checks use the second, so re-encoding is not a change. Changes are planned under the tree's writer on the head: the files
that a change makes are stored with cuts at inner chunk boundaries, so a shard rewritten for one inner chunk names the rest of its bytes again, and a new layout that keeps the inner chunks copies their bytes. Levels of a
pyramid record the source generation they were made from; a refresh compares that generation with the head chunk by chunk and recomputes only the cells that changed chunks reach, level after level.
Arrays with codecs, types or grids that are not understood are kept as files and never decoded.

### Versions of datasets

A captured prefix of data files is a version of a dataset. Feeds and Iceberg tables are derived from versions, by content: the feed names files by SHA-256, and a table has its own keys `data/PARTITION/SHA-256.parquet`, written as rows that
name the source's manifests. So neither depends on what the dataset's names mean later, and the captures stay the only word on what a version is. A publication reads the table's own metadata, adds a snapshot per capture, and is one transaction that is conditional on the
pointer it read. There is no store feature, root kind or journal record for it (section 16ze3).

### Compound generations

Four parts make an application's state one thing with a history (DF204-DF207). A capture is the *name* of a compound generation; a [view](#views) is the right to read one; a stage (section 16zx3) is the next one while it is not
decided; a transaction over objects and roots (section 16zx) is the only place where one becomes the present. Going back (section 16zj2) adds nothing to these: it is a transaction whose content is `from` older generations and
`restore_prefix` of a snapshot, conditional on the state that the capture before names, with the next capture's record as one more participant. So the record and the state it describes are decided by one frame of the journal, and
history only grows: generation numbers, inode numbers and version IDs are never given out twice, and a restored state shares every node with the old one. Retention counts generations but asks which of them captures name,
under a count of publications that makes the question and the removal one step. All of this is a decision of one server's journal. Across servers there is no common moment: a capture arrives with its record last, and that is all a reader there may rely on.

### Workspaces

A workspace (section 16zj3, DF211) shares what cannot change and nothing that can. Its members are forks with identities of their own, so every writer, reservation, retention rule and collection sees ordinary roots, and the series' record holds the
lineage. Three things are derived from that lineage: what a file of changes may leave out, what a receiver must prove to have, and the common state of a three-way comparison. The file is an archive's container opened as a store that has only
some of its chunks; it plays the source of an ordinary transfer, so completeness is decided by the receiver's walk from each root, never by what the file claims. Applying is a transaction from section 16zx whose content is `from`
generations of the workspace and one new snapshot per object member. Common states are pairs of generations, one per series; the newest pair is the base only if it is newer than all others on both sides.


### Tables that move

Iceberg metadata up to version 3 holds absolute names, so a table's identity includes its place. Section 16zj4 (DF215) treats a table as what it is, a closure of immutable objects with a pointer, and moves it with the parts that
are there: references to content by transactions, a stage as the place where the new table is complete before it is visible, an archive as its form in a file. It adds no format to the store. What it knows of the
format is where names and the lengths of named files are; Avro records are cut and joined, not decoded into something of our own, so a field of a later writer survives. The state of a table is a digest over names, sizes and SHA-256
of the closure; an increment names the state it was made against, and the destination is compared by content.

### Training corpora

A training job needs samples, not files: the same ones, in the same order after a restart, a disjoint share for each worker, and a record of which data a model saw. Section 16zj5 (DF218) keeps a corpus as a file tree, so
each generation is a tree generation that holds its shards, files and lines by reference and needs no new store feature. What it adds is identity and order: a sample's ID is a digest of its parts' names and bytes, independent of where
they lie; pages of a few thousand records end where an ID's digest says, so a change rewrites only the pages it falls in; a root over the pages names the exact membership, which a reader checks against the head and one page.
Lineage (sources, parents, a declared derivation) is beside the root, so two histories that reach the same samples reach the same root. Orders are functions of the root, a seed and an epoch, and a rank's share of an order, so a
reader resumes by position and nothing about a reader is stored. Builds compare their sources by the catalogs' structure (section 16zm) or trees' generations and read only what differs.

### Interval collections

Annotations and variant calls are sorted text files whose readers want the records over a region. Section 16zj10 (DF237) keeps such a file as a file tree generation: the
input byte for byte, taken by reference, beside a head that cuts the records into pages. A page ends where a line's FNV-1a hash says (or at a contig's end or a size
bound), so the cuts depend only on content; the head gives each page its contig, first and last begin, largest end and SHA-256. A query reads the pages of the contig whose
first begin is before its end and whose largest end is past its begin, and checks each line by tabix's rules, so long features cost the pages they span, not a scan. A
change rewrites only the pages it falls in, and the following ones until a new cut meets an old one. The root is a function of the exported bytes, so a changed generation
has the root of a fresh import of its own export, and an independent program (DF237's code/verify.py) computes it. The pages are layout, not a derived index to rebuild:
they are checked against the root on verify and kept by every path that keeps a tree.

### Views

A view (section 16zx2, DF205) is a read session over one cut of many roots. Four identities are kept apart: the cut, a SHA-256 over names, IDs, generations and commitments of the members; the
session, a UUID with a time to live; the roots, which are ordinary snapshots and generations; and packs and caches, which may change under all of them. The cut is found as a capture's is,
but nothing is published for it: the roots are pinned where the locks that make the instant are still held. A volume in use is frozen into one of its writer's own checkpoints, which the
writer removes once it is replaced and unpinned; a bucket gets a snapshot, by its catalog's change log in the time of what changed, or none if an open view made one of the same content.
`views/ID.json` makes the pins hold across processes and names the snapshots made for the view before they exist, so a crash leaves nothing. It is a lease, no root: its loss costs the
right to go on reading, never content. Its time is written ahead, at most once per ttl. Reads resolve paths to the readers of the members, and lists merge them in key order, so S3 clients need nothing new.

### Selections

A selection (section 16ze2, DF213) is a member of a view whose Parquet files are cut down to columns and row groups. Three kinds of knowledge are kept apart. The *contract* is an over-approximation: a condition is evaluated on ranges, every literal is the hull of
what readers may take it for, and whatever is not known keeps the row group, so a mistake about a reader's semantics costs bytes and not rows. The *evidence* is made from the values: facts per column chunk, named by the
chunks of the CAS that hold its bytes and by the type that orders them. So they are true for that content for ever, are shared by every file and version that has it, and need no invalidation. A footer's claims are a different thing: they are used only on
request, and compared when facts are there. The *presentation* writes nothing: a file is a list of ranges and a new footer by the projection of section 16ze, with an ETag over that description. The view's file holds
the request and a digest of the result; after a restart the result is made again and must have that digest, or the member cannot be read. Facts are in `plan-cache/`: a log of two files, checked by record, without fsync, since a loss costs a decoding.

### Pools

A pool (section 16zk, DF180) records which of several stores keep which immutable roots. The unit of placement is the lineage, all generations of a volume, tree or series or all snapshots
of a prefix: each member has complete closures and its own collector, and no garbage collection crosses stores. A sample of the closure's chunk digests finds the store that has most of the content; the choice is
recorded, not computed again. Intent has one writer, a catalog object at the home member under conditional writes, with an epoch that a takeover raises; presence is what
the members answer for a commitment. It is no store format or feature: older builds read every member, and cannot be members.
Since DF229 the members are the custodians of what the record says: a member keeps every root that a catalog copy at it records, against its own
retention and deletions, until that pool drops it. Copies move from holder to member directly, by a grant derived from the holder's credentials that
admits only the reads of those roots' transfer; and a receipt separates what was planned (the catalog), what is present and kept (each member, now)
and what was proven when, for a decision that a generation is safe to rely on.
A replica (section 16zl, DF181) is a series of captures on a second server. Commitments make its state comparable without trusting it, a check
reads its storage without trusting its index, and `since` limits both to what two generations do not share. The receiver never merges.

### Owners

An owner (section 16zn, DF184) is a named list of the buckets, volumes, trees and snapshots that somebody's work consists of. Three things stay apart:

- **What a root is** does not change: IDs, commitments, readers and retention are as before, and the roots do not name their owner.
- **Whose it is** stands in the owner's record, a small file tree of its own with one file per root. A change costs what changed in it, whatever the owner or the
  store has. A root has one owner or none, and nothing follows from a name: a bucket is meant by its name and the instant it was created. Snapshots of owned
  buckets and forks of owned volumes and trees get the owner of what they are made from; the row is durable before the root is.
- **Where its bytes are** is nobody's: chunks are shared by all roots of the store and freed when no root names them.

Below `/_zeros3/owner/NAME`, a prefix that the signature covers, a client sees one owner's roots and makes roots that are the owner's. What is served there is a list; all that takes or
tells digests is not on it, so content enters as bytes and nothing says that the store had them. This narrows one credential, it does not add any.

Immutable roots can lie in a store without being in anybody's way. Buckets cannot, since their names are the store's. `detach` therefore takes a checkpoint, one
instant of everything as in a capture, and removes the buckets; `attach` publishes the snapshots' manifests again, with their version IDs and
times. In between, and after a crash until one of the two is finished, commits to those buckets are refused at the point where commits are ordered. A detached owner with its record is a set of
immutable roots, which archives already carry between stores. No format or store feature is new: older builds see a tree, serve everything, and add nothing to the lists.

### Ordered streams

A stream (section 16zh, DF177) is a convention over ordinary objects, kept by its client: segments grown by appends, an
index object beside each, and a catalog. No format or store feature is new. The order of the
lines is the only identity; times and series are read out of them by a declared rule.

- A segment is closed by its size alone. An append names the size it extends, so nobody can add to a closed one, and
  its row in the catalog, itself an append at a known size, can only be written once.
- The index follows the bytes. A crash leaves it short; readers scan the rest, the next writer continues it.
- A block's entry holds its SHA-256, up to four time intervals and a compressed set of its series. Entries may only claim too
  much, and lines are checked again, so a selection is exact. Frames are chained from the stream's rule and the segment's offset to the link
  in the catalog, and a pin's digest covers the links: one digest proves any selection of bytes, though not that a writer indexed honestly
  (`stream verify` does).
- Retention commits the new start first, deletes objects next and rewrites the catalog last; each step can be repeated.
- Consumers (section 16zh2, DF226) keep places, not bytes: a receipt names an offset and proves the bytes before it with a frame link of the
  index and a SHA-256 of what follows the frames, so it is checked in any copy by the read that goes on from it. Receipts on the server are
  ordinary objects written with If-Match; a hold is an empty pin whose name carries its lease, so an older client keeps it as a pin.

### State of a stream

A state (section 16zh3, DF225) is a pure function of an exact prefix of a stream, stored beside it as ordinary objects by its
client: a catalog of generations and immutable runs of sorted entries. No store format is new.

- A build reads the suffix since the last generation through the stream's verified read path, and writes one run of what changed;
  values of a key merge (latest: by stream or time order; windows: sums of counts and exact decimals), so it needs nothing of older runs
  but the ids of records, looked up by a Golomb-coded set per run and the block it points at.
- Runs within a factor of two in size are merged, so an entry is written O(log n) times (as differential dataflow's arrangements);
  a run is named by the generation that wrote it and its SHA-256, so retention can delete any run of a generation up to the newest that no
  kept one names, also those of builds that lost a race.
- The SHA-256 of the source bytes is carried by its hash state from generation to generation, so a generation names its exact prefix
  without reading it again, and `verify` can rebuild and compare.

## Portable bundles

Portable bundles contain logical storage state, never physical pack/tier state.

A full `.zs3b` contains one exact snapshot descriptor, all referenced
manifests, and every unique logical chunk once.

A delta `.zs3d` contains the complete target metadata but omits payload for
chunks already present in one exact base snapshot.

Imported targets become ordinary snapshots in the destination store; the
binary formats are specified in [../BUNDLE_FORMAT.md](../BUNDLE_FORMAT.md).

## ZeroS3-native transfer and repair

The native protocol exposes logical chunk identity to compatible clients.

A typical delta transfer is:

```text
discover endpoint
   |
build or fetch logical chunk plan
   |
negotiate missing hashes
   |
transfer only missing chunks
   |
commit ordinary destination object
```

Bulk v2 batches the same logical chunks to reduce HTTP request count without
exposing pack representation.

Peer repair reuses logical chunk identity as well. Candidate bytes fetched from
a configured peer are independently SHA-256 verified before publication. The
wire contract is specified in [ZEROS3_PROTOCOL.md](./ZEROS3_PROTOCOL.md).

## Physical tiers

Packed copies can live in hot, warm, or cold roots. Tier placement remains a
physical concern and is not exposed as AWS S3 StorageClass.

Tier policy is evaluated over logical roots, and a shared chunk inherits the
hottest requirement among all roots that reference it.

For example, a chunk referenced by both a current object and old history stays
hot while the current reference exists. Once only cold-eligible roots remain,
rebalance can move it colder.

The newest generation of a volume or file tree is a `current` root; older ones are `history` roots where a rule for history
applies to them, else current ones too (DF200). The content a
map node names has the hottest tier of the roots that reach the node, which the full scan finds by walking down from the
roots and the live graph by keeping, for each node, how many of its references come from each tier: a commit reads only the
nodes that its predecessor alone still reaches. The nodes themselves stay where current maps are, so that no mark, listing
or read plan waits for a remote.

### Remote pack bodies

A cold pack's body can be offloaded to an S3-compatible bucket
(`zeros3 remote init|offload|recall|collect|status`). Offload uploads the pack,
or a bundle of small packs that arrived together, as one immutable object,
reads the object back and checks its SHA-256, records a sidecar
`<id>.remote`, and renames a sparse stub over the local pack. The stub has the
pack's size, index and footer and a `ZSRB` header magic; store feature
`remotepack` fences older binaries.

The locator, its runs and all layout checks read the stub locally, so opening
the store makes no remote request. `openPack` overlays the remote body: a
bounded page cache fetches missing pages with validated ranged GETs, and a GET
prefetches the remote ranges of the chunks ahead of it. Every record is still
SHA-256 verified. Cold packs holding live manifests stay local. Removing or
replacing a stub retires its sidecar; `remote collect` deletes an object only
after a grace period and only when no live sidecar names it.

Maintenance rewrites the live part of a mostly dead object only when collection
could delete the old one, and weighs how long backups will still keep it
(DF166). That forecast places data. A delete needs the live set, the sidecars,
the registry read at that moment and the objects its roots name.

A body rebuilt from others (a delta over its bases, a structured representation)
learns its reads in steps: envelope headers, then programs, then base pieces.
Each step is planned as a whole, so it costs one round trip however many pieces
it names, and a whole read also plans its closure ahead, by relative position
(DF164). Plans are hints: the reader of a piece still fetches, waits for and
verifies it as before. Gaps between planned ranges are bridged up to 64 KiB;
wider ones only when there are more requests than free slots. A reader that
stops early gives up the fills that nobody else waits for.

Whole reads of volumes and file trees are planned too (DF200). The inner levels of the map are read a level at a time, its
leaves in windows that shrink when the reader jumps, and the contents of the files or blocks to come in windows of up to 16 MiB of
stored bytes, started when the reader has passed the middle of the last one. Marks and `verify` read maps a level at a time.

DF23 adds four things. Offload hashes each pack again from its local bytes
(they must reproduce the pack id) and writes a **read index** into the stub's
body hole: per-page SHA-256 digests of raw records, the block tables of
restartable records and the dictionary records. A partial read takes block
metadata only from that local index and fetches only the covered blocks, so
remote bytes are never trusted for metadata. Read-ahead and gap merging follow
the measured bandwidth-delay product and split into parallel GETs on fast links.
The handoff is staged (DF167). Four objects are under way at once, with one
shared bound on upload buffers; each is asked for, sent if it is not there, read
back whole, and gets its sidecar and stub staged. One goroutine then reads the
owner fence, once for all that are ready, and publishes. Object names are
content, so the remote is the record of finished steps: an object left by an
interrupted run, a recall or a backup is read back and used, never believed; a
broken multipart upload goes on with the parts whose size and MD5 the endpoint
lists; a broken read-back goes on where it stopped. Recalled members of a bundle
return to it while every pack of it is back or still there. A recall proves the
pack by its id as the bytes arrive, instead of decoding each record, takes what
the page caches hold, and keeps its staged part when the link breaks.

`remote-cache/` keeps fetched pages across restarts (CRC-checked, bounded,
disposable). Since DF165 it is one sparse page file and an index of 64-byte
records, one per extent of eight neighbouring pages of an immutable object. Each
request credits the extents it touches with what fetching them would have cost,
a share of a round trip and the transfer; the extent with the least credit per
page and unit of time leaves whole, and a new one worth less than twice that is
not written. A page is named by its object's recorded SHA-256 and checked by a
CRC that covers that name, then by the reader's own digests as before, so the
cache can lose pages but never vouch for any. An applied `tier rebalance` recodes packs moving whole into cold as
LZRC and, when the store has a remote, continues with the ordinary offload.

## Maintenance

The maintenance commands all operate on the same logical/physical separation.

- **compact** packs live loose chunks without changing manifests.
- **gc** removes unreachable loose chunks and fully dead packs.
- **repack** rewrites selected partly-dead packs with verified live records.
- **tier rebalance** converges physical placement toward content-aware tier
  policy.

Old physical copies are removed only after required replacement content is
durably published and verified.

Several destructive physical-maintenance operations currently require
exclusive store ownership. Online maintenance does gc, repack, history
pruning, optimization and, with `-maintenance-placement`, tier placement,
remote offload, remote compaction and collection while serving.

A damaged sealed pack is repaired online by replacing it with the same bytes. Its id fixes them,
so locators, generations and pins stay valid and no reader has to be drained; a pack that
maintenance retired meanwhile is not brought back. From a set the bytes go into the same file (DF233):
the slices that fail their digests are rebuilt, the pack with them in place is proven by its id,
and only then are they written and read back, under the hold a rename takes. A staged copy is left
for lost packs and damage beyond 64 MiB. Until then requests, but not verification or
maintenance, decode its records from the pack's protection set.

### Metadata generations

Protection sets in domains (section 16j) bring back packs. A *metadata generation* (section 16j2, DF156) in the same
domains holds the rest, so that the domains alone rebuild the store:

| Class | Paths | In a generation |
|---|---|---|
| authority | `FORMAT.json`, journal with sealed history, part pages and keys, snapshots, volume and tree roots, flush logs, manifests, authority bodies, representations, tier policy, `PROTECT.json` | yes |
| payload outside packs | loose chunks, open segments | yes |
| packs | `packs/`, `tiers/*/packs/` | by id; their sets hold the bytes |
| derived | namespace checkpoints, locators, similarity index, pack sidecars | no, rebuilt |
| local or disposable | locks, ack watermark, handoff record, caches, staging, quarantine | no |
| a remote's local files | `REMOTE.json`, `REMOTE-MANAGED.json`, sidecars and stubs in `tiers/*/packs/` | yes (DF233); a stub as the sparse file it is |
| remote bodies | bucket | no; the managed backup covers them |

- **Bytes.** Files are cut into 64 KiB pieces named by SHA-256, in ordinary packs that are coded like any
  other. A piece is written once and named by later generations. Small packs of pieces are merged as in a log-structured tree.
- **Table.** Path, attributes and pieces of each file, itself in pieces cut by path, so a change rewrites little of it.
- **Root.** `gen-<sequence>.zpg`, 1 to 2 KB for most stores, in every domain, names the metadata packs and the table. It is
  the commit point and all that a restore starts from.
- **One moment.** Roots are read before what they name. The journal's and the open segments' ends are read
  together under the commit lock, and collection waits because the pass holds the maintenance lock.
- **Retention.** The newest generation pins the sets of its packs. It is replaced only when the next one is durable in
  every domain.

Without domains the generation lies in `protect/meta` as one copy, and names no packs (section 16j3, DF201). In both cases it also
mends the store at hand:

- **Judgement.** A file's own proof decides, not the generation: its name (chunks, pages), checksum (roots, records, history segments,
  descriptor) or chain of frames (journal, open segments, record groups, flush logs). A sound file is never written. For a damaged one the candidate is the live
  file with the generation's pieces where the two differ, and it must prove itself as a whole. Keys, tier markers and loose manifests have no proof
  of their own and never change, so there a difference is the damage.
- **Append-only files** keep their offsets for ever, sealed and folded journals included. So an old generation mends the old part of a longer file, and the
  frames behind it must continue what was mended.
- **History sealed after the generation** is in it as raw frames. Offline these replace the damaged seal: the state before the seal, with the
  frames after it.
- **`FORMAT.json`** has a second copy in `protect/`, written before the file itself, so it never lacks a feature.
- **Writes** go into the same inode, over the damaged bytes: readers keep their files, a racing deletion wins, a crash leaves less damage.
- **Capture.** A file that fails its check never enters a generation; the pass mends it first.

## Durability model

The recurring publication pattern is:

```text
stage bytes
fsync file
rename into place
fsync containing directory
publish higher-level reference
```

The exact steps vary by structure, but the rule remains the same: lower-level
immutable data becomes durable before a higher-level reference can make it
visible.

The namespace journal commit is the final acknowledgement boundary for ordinary
object mutations.

## Concurrency model

One server process owns a store for normal operation.

In-process synchronization protects namespace commits, pack-state publication,
grouped loose-CAS publication, snapshots, and format upgrades. The filesystem
store lock separates live serving from exclusive maintenance.

ZeroS3 is not a distributed multi-writer system.

### Budgets

A budget (section 16zn, DF186) limits a scope: buckets and key prefixes that the operator names. Its account is not stored. It is summed
from one consistent view of the namespace when the policy is attached, while every later commit is added, and then changes inside
the critical section that applies a commit, between the journal frame and the namespace. A body holds its size before it is read;
the commit's check, under the same lock that orders commits, turns the hold into usage. So usage and holds together stay within
the limit, and recovery has nothing to do. The bound of unique bytes is the last scan plus all bytes committed since the scan
began; the scan lists visible objects before retained versions, so that a root that moves between them is seen. It follows the
chunk lists of manifests and parts, not the bodies that may serve them, so maintenance does not change it.

### Changing the store under a server

`zeros3 serve` answers through a front that sends each request to the store served now
(DF183). A live handoff uses it to separate two roles that a stop and a start give up
together: the **pinned view**, which only reads and can stay for as long as a download
needs it, and the **publisher**, of which there is one at any time. The old store ends its
writing (journal and segments closed, background jobs ended) but stays open for reads; writes
wait at the front; the copy is committed; the new store opens as the writer and gets every
new request. The old one is closed after its last reader. The authority stays the source's
`HANDOFF.json`, on one machine: this is a planned move and no failover.

## Why the design stays compact

Most higher-level features are compositions of a few primitives:

```text
CDC + CAS
  -> deduplication
  -> edit reuse
  -> delta transfer

immutable manifests + roots
  -> history
  -> restore
  -> snapshots
  -> forks
  -> bundle metadata

logical identity independent of physical placement
  -> packs
  -> compression
  -> locality
  -> tiers
  -> repack
  -> rebalance
```

This capability density is deliberate. New features should preferably extend
these mechanisms or introduce one reusable primitive rather than create a
parallel storage model.

## Security boundary

ZeroS3 currently provides SigV4 authentication, optional TLS, content-integrity
verification, bounded parsing, and explicit version checks.

It does not currently provide IAM/STS, policy/ACL evaluation, KMS-backed
encryption, multi-tenant isolation, or distributed consensus. An owner's view ("Owners") is for order, not for protection from
whoever has the credential.

See [../SECURITY.md](../SECURITY.md) and
[OPERATIONS.md](./OPERATIONS.md) for deployment guidance.

## Related documentation

| Document | Purpose |
|---|---|
| [../README.md](../README.md) | overview and quick start |
| [../STATUS.md](../STATUS.md) | maturity and format policy |
| [../S3_COMPAT.md](../S3_COMPAT.md) | S3 contract |
| [OPERATIONS.md](./OPERATIONS.md) | operator procedures |
| [ZEROS3_PROTOCOL.md](./ZEROS3_PROTOCOL.md) | content-native protocol |
| [../BUNDLE_FORMAT.md](../BUNDLE_FORMAT.md) | portable snapshot artifacts |
| [BENCHMARKS.md](./BENCHMARKS.md) | measured behavior |