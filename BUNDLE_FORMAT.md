# ZeroS3 portable snapshot bundles

This is the normative file-format reference for ZeroS3 portable snapshot artifacts. The default full and delta formats are **v1** and are independent of live CAS pack/tier layout. An opt-in changes-only delta uses explicit version 2. An incompatible future artifact change must use an explicit new version/magic rather than silently reinterpreting v1. Current project maturity/format policy is summarized in [STATUS.md](./STATUS.md).

Two artifacts move one immutable snapshot between stores. All integers are
big-endian; the magic decides the format, the file extension is only a convention.

| | full bundle | delta bundle |
|---|---|---|
| format | **full bundle format v1** | **delta bundle format v1** (not "bundle v2") |
| extension / magic | `.zs3b` / `ZS3BNDL1`, footer `ZS3BEND1` | `.zs3d` / `ZS3DLTA1`, footer `ZS3DEND1` |
| carries | descriptor, all manifests, every unique chunk once | descriptor, **all** manifests, every unique chunk as a record, payload only for chunks the exact base lacks |
| standalone | **yes**, self-contained archival primitive | **no**, depends on one exact base snapshot |
| `inspect -verify` needs | nothing | `-base-store DIR` holding the base |

## Full bundle v1 (`.zs3b`)

A full bundle is an offline, self-contained, self-verifying copy of **one** immutable
snapshot: its descriptor, every manifest it references, and every unique logical
chunk those manifests need. It carries logical content only, never pack IDs,
offsets, loose paths, tiers, StoreID, pack codec state or journal records.
A full bundle is one stream in this order:

```
header | snapshot descriptor | manifest records | chunk records | footer
```

### Header (36 bytes)

| off | size | field |
|----:|-----:|-------|
| 0 | 8 | magic `ZS3BNDL1` |
| 8 | 2 | format version = 1 |
| 10 | 2 | flags = 0 (any other value is rejected) |
| 12 | 4 | snapshot descriptor length (14 … 256 MiB + 14) |
| 16 | 4 | manifest count (≤ 4,000,000) |
| 20 | 8 | unique chunk count (≤ 2^25) |
| 28 | 8 | total unique logical chunk bytes (≤ count × 256 KiB) |

### Snapshot descriptor

The exact stored frame of the snapshot (`ZSS1` magic, version, canonical JSON
payload, CRC32C), unmodified; it is parsed with the store's snapshot parser.
SnapshotID, CreatedAt, source bucket/prefix, the ordered entries and each entry's
manifest UUID/SHA-256 are preserved verbatim. No new snapshot ID is ever minted.

### Manifest records (count from the header)

One record per distinct `ManifestUUID` in the descriptor, in ascending UUID order:

| size | field |
|-----:|-------|
| 36 | canonical lowercase UUID text |
| 32 | SHA-256 of the manifest bytes (must equal the descriptor's `manifest_sha256`) |
| 4 | manifest byte length (1 … 64 MiB) |
| n | the manifest file's exact bytes |

Each manifest must hash to its SHA-256, parse as manifest v1 (CDC v1, `sha256`),
carry its own record's UUID, list chunk references of length 1 … 262,144 whose
sum equals `total_length`. Unreferenced, missing, duplicate, out-of-order or
hash-conflicting records are rejected. Manifest bytes are carried verbatim in any
encoding (JSON, `ZMF2`, `ZMF4`); an import raises the store feature of each binary
encoding it adds (`manifestbin`, `manifestbin4`), so builds that cannot read them refuse.

A paged manifest (`ZMF5`, DF145) is carried as an image that needs no store: `ZMI5`, the
uvarint length and bytes of the `ZMF5` record, then the uvarint length and bytes of each
distinct list node where a parents-first walk of its tree first meets it. The record's
SHA-256 is that of the `ZMF5` record, each node must match the digest that names it, and
nothing may follow the last node. Its nodes are not chunk records. An import adds
`manifestpages`. Importers before DF145 refuse such a bundle (the bytes do not hash to the
recorded SHA-256); the other bundles are unchanged.

### Chunk records (count from the header)

One record per distinct chunk digest referenced by any manifest, in ascending
SHA-256 byte order:

| size | field |
|-----:|-------|
| 32 | SHA-256 of the **uncompressed** chunk; this is the chunk identity |
| 4 | logical length (1 … 262,144; must equal every manifest's length for the digest) |
| 4 | stored payload length |
| 1 | codec: `0` raw, `1` DEFLATE (RFC 1951) |
| n | payload |

Raw requires stored = logical. DEFLATE requires 0 < stored < logical; it is
decoded with a hard output ceiling of the logical length plus a one-byte probe,
must end exactly there with no trailing compressed bytes, and the SHA-256 of the
output must equal the digest. Exporters keep DEFLATE only when it saves at least
1/16 of the chunk, so `-compression off` and incompressible data stay raw.
The record sequence must equal, exactly, the sorted unique set derived from the
manifests: no missing, extra, duplicate or reordered record is valid.

### Footer (64 bytes)

| size | field |
|-----:|-------|
| 8 | magic `ZS3BEND1` |
| 8 | total stored payload bytes |
| 8 | raw record count |
| 8 | DEFLATE record count |
| 32 | SHA-256 of **every preceding byte** of the bundle |

The statistics must match the records, the hash must match, and the file must end
exactly after the hash; trailing bytes are invalid. A reader that has not checked
the footer has only *parsed* the bundle, not *verified* it.

### Determinism

The descriptor uses the store's canonical order, manifests are written in UUID
order, and chunks are written in SHA-256 order. Physical layout does not affect
the output, so an unchanged snapshot exports byte-identically for
`-compression off` and, with the same Go DEFLATE implementation, for
`-compression auto`.

### Import and publication guarantee

Import is offline and requires exclusive store ownership. Missing chunks are
published through the grouped durable CAS path: when the store's write policy
packs small objects, the bundle's payload reaches the direct-pack size and the
store is already at the compressed-pack format level, they are staged into
packs holding each record's verified bundle coding (raw or DEFLATE, not coded
again); the staged pack is re-read after its fsync and every record must
match the bytes written (a keyed 128-bit check) before it is published. Otherwise they become loose chunks.
Existing loose, packed, warm, or cold copies are reused only after a verified
read; an unreadable copy can be repaired from the verified bundle payload.

Manifests keep their original UUIDs. An identical existing manifest file is
reused, while the same UUID with different bytes aborts the import. In a store
already at the segment format level, a manifest of at most 64 KiB is stored as
an inline manifest record (named by the SHA-256 the descriptor records, as
ordinary writes store small manifests), committed in groups; otherwise it is
staged as `manifests/<uuid>.json`. An import never raises the format level of
an existing store, even an empty one, and records no feature beyond those of
the manifest encodings it carries. A store that the import itself creates
starts at the segment level, the one the first small write of a new store
selects, so its chunks and manifests go straight into packs and segments. That
excludes no build: every build that accepts the features a new store records
supports the level. With `ZEROS3_PACK_FORMAT=1` the created store stays at
format 1 and receives files.

The snapshot descriptor is published **last**, after the footer hash and EOF
have been verified. This is the atomic logical-publication boundary. An
interrupted import may leave unreachable immutable chunks or manifests, but it
never exposes a partial snapshot and does not modify the ordinary namespace or
journal.

Re-importing the same bundle is idempotent. Reusing a SnapshotID with a
different descriptor is rejected.

## Delta bundle v1 (`.zs3d`)

A delta bundle is **target snapshot MINUS the chunks one exact base snapshot
already holds**. It works on logical identities (SHA-256 + logical length), not
on bytes of `.zs3b` files, and has no binary-patch or sub-chunk codec: CDC
already isolates unchanged content.

```
T = target unique chunks, B = base unique chunks (from the base's verified manifests)
payload set        = T - B   -> raw / DEFLATE records
base-reference set = T ∩ B   -> codec 2, logical length only, no payload
```

The artifact still describes the **whole target**. It contains the target
descriptor, every target manifest, and one record for every target unique
chunk. Manifests are included even when the base already has them so the delta
can describe and validate the complete target structure independently.

Only chunk payload bytes supplied by the declared base are omitted. Deleted
objects need no explicit record because the target descriptor simply omits
them.

```
header | target descriptor | manifest records | chunk records | footer
```

### Header (120 bytes)

| off | size | field |
|----:|-----:|-------|
| 0 | 8 | magic `ZS3DLTA1` |
| 8 | 2 | format version = 1 |
| 10 | 2 | flags = 0 (any other value is rejected) |
| 12 | 4 | target descriptor length (14 … 256 MiB + 14) |
| 16 | 4 | manifest count (≤ 4,000,000) |
| 20 | 8 | target unique chunk count (≤ 2^25) |
| 28 | 8 | target unique logical bytes (≤ count × 256 KiB, ≥ count) |
| 36 | 8 | payload chunk count (≤ target chunk count) |
| 44 | 8 | payload logical bytes |
| 52 | 36 | base snapshot ID (canonical lowercase UUID text) |
| 88 | 32 | SHA-256 of the **exact stored base descriptor frame** |

The base is identified by both snapshot ID and the SHA-256 of its exact stored
descriptor frame. A snapshot with the same ID but different descriptor bytes is
not an acceptable base.

Target descriptor and manifest records use the same representation and checks
as a full bundle: descriptor frame verbatim, manifests in UUID order.

### Chunk records

One record per target unique chunk, ascending SHA-256 order, same 41-byte layout as
a full bundle (digest, logical length, stored length, codec):

| codec | meaning | stored length |
|------:|---------|---------------|
| 0 | raw payload | = logical |
| 1 | DEFLATE payload | 0 < stored < logical, bounded decode, SHA-256 of output = digest |
| 2 | **base reference** | must be 0; no payload bytes follow |

Validation uses a delta-specific length rule (the pack rule plus codec 2). A
base-reference chunk must be a member of the base snapshot's inventory with the
same logical length; conversely a chunk the base holds must be a base reference.
A digest recorded with two lengths (target vs base) is invalid. Membership is
always against the declared base snapshot, never against whatever the destination
CAS happens to contain.

### Footer (72 bytes)

| size | field |
|-----:|-------|
| 8 | magic `ZS3DEND1` |
| 8 | total stored payload bytes |
| 8 | raw record count |
| 8 | DEFLATE record count |
| 8 | base-reference record count |
| 32 | SHA-256 of **every preceding byte** |

Counts must match the records and the header, the hash must match and the file
must end exactly after it. Output is deterministic for a fixed base, target,
compression mode and Go DEFLATE; with `-compression off` two exports are
byte-identical, regardless of loose/packed/tier layout of either snapshot.

### Dependency, verification and import

* **Not self-contained.** Export requires both base and target snapshots in the
  same store. `BASE == TARGET` is valid and produces full metadata with zero
  payload. Export never falls back to a full bundle; use `.zs3b` when an
  archival, base-independent artifact is required.
* **Inspect.** `bundle inspect -in FILE` auto-detects the format and can parse
  delta metadata without the base. Full verification requires
  `-base-store DIR`, because omitted payload can only be validated against the
  declared base. Verification checks the exact base descriptor, manifests,
  inventory, every base-reference membership and length, every referenced base
  chunk, payload records, footer, and EOF.
* **Import.** `bundle import -store DIR -in FILE` resolves the embedded base
  **before any payload is read**. A missing or changed base, damaged base
  manifest, or unreadable base-referenced chunk fails the import before target
  publication. A delta cannot repair a damaged base because it contains no
  payload for base-reference records. Payload chunks and manifests use the same
  import path as full bundles (packs, inline manifest records), manifests keep
  their UUIDs, and the target descriptor is published last. Namespace,
  journal, history and tier policy remain unchanged.
* **Chains.** An imported target is an ordinary snapshot and can become the base
  of the next delta. Each delta names exactly one base, so chains such as
  `S0 -> S1 -> S2` must be imported in order. There is no automatic chain
  search.
* **Reading in place.** `bundle list`, `cat` and `extract` open any set of
  bundles without a store. A delta is usable when the exact base its header
  names (snapshot ID and descriptor SHA-256; for a volume bundle, generation and
  commitment) is in the set. Every chunk read is checked against its digest;
  `extract` also checks each file's trailing SHA-256 first.
## Changes-only delta v2 (opt-in)

`bundle export -base-snapshot BASE -snapshot TARGET -changes-only`
writes version 2 in the `ZS3DLTA1` header. The default remains v1.
Version 1 readers refuse version 2 at the header check.

Version 2 retains the fixed header and footer geometry. The descriptor
length covers one canonical JSON edit record with the target scope,
entry count, manifest count, logical bytes, portable descriptor SHA-256
and strictly sorted unique key edits. An edit carries the exact replacement
entry or omits it to delete the key. The receiver rebuilds the portable
descriptor from the exact base and checks its digest and summary.

The header's manifest count gives the number of manifest records carried.
A target manifest present in the base under the same UUID and digest is
omitted. Conflicting digests for one UUID fail validation. The stream carries
novel chunk records in digest order and omits all base-held chunk records.
The footer's base-reference count describes logical reuse. Both versions
check that each reused chunk is readable with the expected length and digest
before publishing a destination snapshot. Header-only inspection reports
declared values. Use `bundle inspect -verify -base-store PATH` to verify
the artifact and the exact base together.

## Volume bundles (`ZS3BVOL1`)

`volume bundle-export` writes one generation of a sparse volume. It is a format
of its own; snapshot bundle readers refuse its magic. Integers are big-endian.

| Part | Bytes |
|---|---|
| Header | magic `ZS3BVOL1`; u16 version (1); u16 flags (1: incremental); u32 root length; u64 chunk count; u64 logical chunk bytes; u64 base generation; 32-byte base commitment (both zero in a full bundle) |
| Root | the generation's root file, byte for byte |
| Chunks | map nodes, overlay runs and data blocks as chunk records of the snapshot bundle format, digests strictly ascending |
| Footer | the snapshot bundle footer (stored bytes, raw and deflated record counts), then the SHA-256 of every byte before it |

An incremental bundle omits what the base generation holds at the same place of
the map. The importer checks each record's digest, then derives the needed
chunk set from the root and its own base, and refuses a bundle whose records
are not exactly that set. The root is published last with its volume ID,
generation number and commitment unchanged. A full bundle needs a store
without the volume; an incremental one needs its base to be the head there.

## File tree bundles (`ZS3BFTR1`)

`tree bundle-export` writes one generation of a file tree in the layout of a
volume bundle, with the tree's root file (at most 4096 bytes) in place of the
volume's. The chunk records are the map nodes the base does not have and the
file chunks they name, without those named by the base's nodes that the
generation replaced. The importer derives the same set from the root and its
own copy of the base and refuses any other, checks the whole tree (names, link
counts, extents, counters), and publishes the root last.

## Archives

`archive create` writes many roots into one tar file (first member
`zeros3-archive/README.txt`). That README is the normative description of the
format, version 1; `archiveReadme` in `zeros3.go` holds its text. Only what
concerns this program is said here:

* An archive opens wherever bundle files do (`bundle list`, `cat`, `extract`),
  also together with bundles. `bundle import` and `bundle inspect` do not take one.
* Volume and tree roots, map nodes and manifests are records, byte for byte. A
  snapshot descriptor is rebuilt from the catalog and the manifests and must have
  the digest the archive records. Verification plans the archive again from its own
  roots and compares records and catalog, so an archive holds exactly what its
  roots need.
* The same roots give the same bytes from the store, from an archive of them and from a
  store that imported them, with the same LZMA or gzip encoder.
* A change to the members, their order, a record kind or a catalog line needs a new
  version or an entry in `features`. Readers refuse both when unknown.

## Recovery files

`archive protect` (section 16j4) writes the set files of `zeros3 protect` for one kept file: magic `ZSPSET1`, version 1, with the
SHA-256 of the file in the place of a pack id. One file with the flag `all` holds all parity columns and every slice digest; without it, each file holds
one of k data or m parity columns. `recoveryReader` in `zeros3.go`, which is written out as `zs3recover.py`, describes the
format in words and reads it.
