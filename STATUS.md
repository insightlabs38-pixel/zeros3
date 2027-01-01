# ZeroS3 status

ZeroS3 is a pre-1.0, single-node, S3-compatible content-aware object store.
Current development emphasizes documentation, interoperability, and real
consumer integrations before additional core feature expansion.

This file is the compact source of truth for maturity, compatibility, supported
deployment shape, and persistent-format versions. For usage, start with
[README.md](./README.md). For the exact S3 contract, see
[S3_COMPAT.md](./S3_COMPAT.md).

## Current maturity

- **Stage:** public preview / pre-1.0.
- **Supported platform:** Linux is the validated target. 64-bit FreeBSD was run
  (14.5, in an emulator); macOS is compiled and type-checked by the tests but
  not run. Windows and 32-bit processors do not build.
- **Implementation:** one production Go source file, `zeros3.go`.
- **Runtime dependencies:** Go standard library only; root `go.mod` has no
  `require` directives and CGO is not required.
- **Deployment model:** one ZeroS3 process owns one store for writes.
- **Availability model:** single-node; no distributed consensus, clustering, or
  automatic failover.
- **Identity model:** one static SigV4 credential pair per server.
- **S3 scope:** Core Client Profile v1, not full AWS S3 parity.
- **Content-native scope:** CDC/CAS deduplication, delta transfer, repair,
  structural history/snapshots/forks, portable snapshot bundles, packed CAS,
  physical tiers, content-aware placement, and cold pack bodies offloaded to
  an S3-compatible bucket behind local index stubs (`zeros3 remote`, DF22),
  restartable LZRC records for cold packs, authenticated partial remote reads,
  a persistent remote page cache and rebalance-driven offload (DF23), and
  managed remote repositories with protected backups (`zeros3 remote manage`,
  `zeros3 remote backup`, DF38): only a managed owner collects remote objects,
  and never one a registered backup root names. A filesystem copy of a store
  with offloaded packs is not a backup.
- **Appends:** PutObject at `x-amz-write-offset-bytes`, a native path that older
  servers refuse, and `zeros3 append` (DF143). An append
  keeps no history version; see [S3_COMPAT.md](./S3_COMPAT.md) for the exact contract.
- **Captures:** `zeros3 capture` (DF179) records buckets, volumes and trees of one application at one instant of one server, and sends,
  archives and restores them as a unit. The state is that of a crash; it is not application-consistent by itself. `capture diff` compares two of them, `capture revert`
  makes the application what it was in one, all parts at one moment and as new generations, `capture keep` retains one (DF207).
- **Views:** `zeros3 view` (DF205) keeps one instant of buckets, volumes and trees readable for as long as somebody uses it, to any S3 client as the bucket `view-UUID` and in
  batches of ranges; it survives restarts and moves of the store.
- **Selections:** `view open -columns -where` (DF213) shows the Parquet files of a member by columns and by the row groups that can match, to any S3 client, without writing them; it rests on facts decoded once per column chunk, not on footer
  statistics. The reader applies the condition again. The file of such a view has version 2, which older builds leave alone.
- **Disks that follow a volume:** `zeros3 volume checkout` (DF209) keeps a raw file at a generation, or a fork's, with work for what differs, proven by digests and
  recoverable at every point; `volume changes`, NBD's `qemu:dirty-bitmap:GENERATION` and RBD diff streams (`export-diff`, `import-diff`) give the same differences to other programs.
- **Pools:** `zeros3 pool` (DF180) places snapshots, generations and captures on several running stores, verifies the copies, repairs them after a
  loss declared by the operator and gives them back from any member. One writer for its catalog; no failover, no redirection of S3 requests, no copies of buckets as such.
  Since DF229 members keep what a pool records against their own retention and deletions, copy from each other by grants that read only those
  roots (nothing passes the client), and `pool eligible` writes a receipt of the copies that are there, kept and proven, by domain and device.
- **Owners:** `zeros3 owner` (DF184) records which buckets, volumes, trees and snapshots belong together, shows a client one owner alone below a signed path prefix, and takes an owner
  out of a store and into another whole. One credential as before: order among projects that trust each other, not access control.
  Since DF231 an owner moves, checks, mends and stages its volumes and trees between servers below its prefix, answered by what it has had, never by what the store holds for others.
- **Decisions and followers:** `zeros3 decide` (DF228) keeps one register of committed generations that a majority of a fixed set of servers agrees on
  (CASPaxos, no log): a writer takes over only if it holds every committed generation, and a stale writer's commit is refused. `zeros3 follow` (DF230) serves a
  bucket read-only on a second server at the source's generations, with versions and settings. Not consensus for objects, no automatic failover.
- **Recovery plans:** `zeros3 recovery` (DF235) writes one self-checking file of a store's roots with their commitments, its settings (versioning, rules,
  owners, tier policy, protection and classes) and which archives, media or domains hold each; `run` restores into a fresh directory, sets what the copies
  lack, and publishes the store only if `check` finds nothing different. Same host only; a serving store's plan is exact per root, not one instant.
- **Replicas:** `zeros3 replica` (DF181) keeps a series of captures on a second server the operator names: missing generations in order, each read back
  and proven there, damage replaced on request. Asynchronous, one writing server, no failover.
- **Budgets:** `serve -budgets FILE` (DF186) limits bytes, objects, retained, staged and unique bytes of named buckets and prefixes, and their
  share of upload slots. A policy among trusted users of one credential, not isolation; volumes, file trees and streams are not counted.
- **Storage accounting:** `zeros3 usage` (DF185) says what each bucket, volume, file tree or named owner takes, with versions and snapshots: what it reaches, what
  only it reaches, and an equal share of what it shares, in allocated bytes that add up to the store's directory. Nothing is stored or enforced.
- **Scopes that leave a store:** `zeros3 archive create -scope s3://BUCKET[/PREFIX]` (DF187) takes a bucket or prefix with every retained version, their IDs and times, as one file into
  another store, says before what it holds (`-plan`), and goes on from an earlier archive. `owner archive` uses it, so an owner moves whole.
- **Restore while serving:** `archive import`, `bundle import` and `owner restore` with `-endpoint` (DF191) bring snapshots, volumes, file trees, scopes with their versions and whole owners into a
  running server, which gets only what it lacks. The result is that of the import with the server stopped.
- **Transactions:** `zeros3 transaction` and `zeros3 rename` (DF188) put, copy, move and delete many objects of one server, by key and prefix, on conditions, all or none, with
  a receipt. The same request can publish the next generations of up to 32 file trees and volumes (DF204), prepared in forks or written in place. One request each; no sessions, one server.
- **Stages:** `zeros3 stage` (DF206) prepares a change of many objects, or of one tree or volume, beside what is served: resumable, checked against the state it was made from,
  committed by one transaction or discarded, with expiry. Objects, trees and volumes of one stage are decided together.
- **Patches:** `zeros3 patch` (DF210) writes the difference between two objects, volume generations or tree files as a VCDIFF file, made from the chunk lists, and applies it on any server or computer
  that has the first of them, as whatever kind of root. xdelta3 reads the files, and its own apply here. One content per patch.
- **Ordered streams:** `zeros3 stream` (DF177) appends lines to segments, indexes them by event time and series, and reads
  selections or all of it in order, with pins and retention. Ordinary objects, one writer at a time; not a broker or a time-series database.
- **State of a stream:** `zeros3 stream state` (DF225) keeps latest values by key, or tumbling windows with exact decimal sums, of an exact
  prefix of a stream, in generations of immutable runs; builds read only what came since; duplicates by id, late records counted. Client-side, one builder.
- **Consumers:** `zeros3 stream consume` (DF226) reads on from a receipt that any copy of the stream proves (restores, tiers), with holds against
  retention; `zeros3 consume` (DF227) keeps a keyed projection of a stream or a change feed together with its place as one tree generation, published by a
  transaction that expects the head: reading at least once, application idempotent (by offset or operation ID), publication atomic; `consume check` replays.
- **Interval collections:** `zeros3 intervals` (DF237) keeps sorted BED, GFF3/GTF, VCF or tab-separated files as tree generations: region reads on the server that give tabix's lines,
  changes that rewrite only the pages they touch, the input exported byte for byte, roots that a fresh import of the export reproduces. Sorted text only: no BAM/CRAM, compressed input or tabix index of an export.
- **File trees changed online:** `zeros3 tree ... -endpoint` (DF197) syncs directories and edits trees on a running server, one atomic generation per command,
  sending only what the server lacks; trees keep devices, FIFOs, extended attributes, ACLs and capabilities. Not below an owner's address, nor while mounted for writing.
- **Branches of file trees:** `zeros3 tree merge`, `tree diff` (DF208) bring forks of a tree together by file identity, with a common generation found from the roots, conflicts listed and nothing
  published until they are settled. Whole files only: contents are never merged. `sync -track` follows renames in a working copy.
- **Tables:** snapshots of immutable Parquet files with schema and partition evolution, branches and tags, stored as a file tree in Iceberg's format
  version 2; plans by partitions and column bounds; a part of Iceberg's REST catalog for other writers (`zeros3 table`, DF212). Row-level deletes of format version 2 (position and equality delete files) from Spark, Iceberg's Java API or `add_deletes`,
  applied by plans, checks, forks, imports and selections (DF242); no deletion vectors (version 3).
- **Arrays:** Zarr hierarchies (format 3) as generations of a file tree, read by zarr-python and TensorStore at the tree's S3 name; selections, box writes, re-layout into or out of shards that keep
  inner chunks' bytes, multiscale levels (OME-NGFF 0.5) that a refresh recomputes only where the source changed, comparison and checks by elements (`zeros3 array`, DF217). Other codecs and extensions are kept, not decoded.
- **Action caches:** Bazel's HTTP remote cache (`/ac/`, `/cas/`) over generations of a file tree: a result is published and offered only while every blob it names, through its trees, is there in its size;
  results are kept as sent and are immutable (a different later result is kept out); trim by age and size never drops a named blob; libraries share chunks with their object files (`zeros3 actions`, DF221). No gRPC, no remote execution.
- **Versions of datasets:** captures of a directory of Parquet files give exact change feeds and verified fetches, and are published as snapshots of an Iceberg table by reference (`zeros3 dataset changes|fetch|publish`, DF214).
- **Iceberg tables that move:** tables of other engines (format versions 1 to 3, with delete files) are verified, cloned by reference, exported whole or by what is new, and imported at any address (`zeros3 iceberg`, DF215). This carries
  tables; it is no catalog and reads no rows. Version 4 and encrypted tables are refused.
- **Training corpora:** generations of samples from WebDataset shards, JSONL lines or files of snapshots, captures, trees or other corpora, by reference, with sample IDs of content, a root of exact membership, deterministic splits and
  shuffles, disjoint shares for ranks, resume by position, lineage, and builds that read only the pages a change falls in (`zeros3 corpus`, DF218). Not opened: compressed tars. Selections of tables find renamed columns by field number.
- **Checkpoints and file trees on a server:** files of a generation under read-only S3 names, boxes of tensors as Safetensors, and restores
  that prove and keep what a host already has (`zeros3 checkpoint ... -endpoint`, DF178).
- **Many consumers of one checkpoint:** a group plans the boxes of all ranks, replicas or stages of a load at once; each stored byte is read and proved once
  for all of them within a bounded buffer, and each consumer still gets exactly its own Safetensors file, by its own request (`zeros3 checkpoint group|fetch`, DF216).
  In memory only; no network bytes are saved: every consumer receives its own.
- **Container images and artifact graphs:** a registry for docker, containerd, oras, crane and others over one file tree (`zeros3 oci`, DF198), with the
  referrers API, signatures and SBOMs kept as long as their subject, layouts with referrers or of one platform, `oci graph`, TLS and the store's credential, and
  registries of one owner (DF220). Rebuilt blobs of superseded releases are kept by the host that rebuilt them. Images are never run.
- **Change feeds:** what the namespace committed, in order, as lines of JSON with S3 version IDs, ETags and the version each change kept: puts, deletes, markers,
  forgotten versions (deletes by version, lifecycle rules), buckets and their settings, uploads, and the trees and volumes that transactions publish; a cursor that is
  checked, never trusted; pages that end at commits, waits for the next change, a snapshot to start or start over from when folds took the history, an owner's scope,
  and a backup that follows a bucket (`GET /_zeros3/v1/changes`, `zeros3 changes`, DF224). Grouped journals (J2) have none.
- **Lifecycle of generations and transitions:** rules that end generations of volumes, trees and record collections by age (days
  after the next one was published, a number of newer ones kept), by kind, owner or root; plans that name what ends, what stays and
  the hold that keeps it (capture, capsule, view or reader, branch base, pool), with the exact bytes that ending releases; bounded,
  restartable runs that apply only what a plan names and the rules still end; carried out by `serve` at midnights UTC
  (`zeros3 lifecycle generations`, `/_zeros3/v1/lifecycle/generations`, DF241). S3 Transition and NoncurrentVersionTransition to
  STANDARD_IA, ONEZONE_IA (warm) and GLACIER_IR (cold) move bytes between tiers; GLACIER, DEEP_ARCHIVE and INTELLIGENT_TIERING are
  refused (501).
- **Experimental, default off:** optional structured representations
  (`zeros3 serve -representations shadow|prefer`) for tar, SQLite, CAR,
  Merkle snapshots, Git, Gzip/Zstd Safetensors/GGUF models, supported RocksDB/Pebble SST and Parquet pages, DEX and CLR assemblies. The ordinary CDC object stays authoritative; see
  [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md). Representations are built
  inline by default; `-representation-build deferred` builds them on bounded
  background workers after the authoritative commit.
- **Release status:** no stable 1.0 compatibility promise yet. Persistent formats
  are explicitly versioned and fail closed when a binary cannot understand
  them.

New core capabilities should be driven primarily by real users, integrations,
or measured bottlenecks rather than speculative surface expansion.

## Good deployment fit

ZeroS3 is currently a strong fit for:

- local or self-hosted S3-compatible development storage;
- research and team artifact stores;
- model/checkpoint and dataset revisions;
- content-heavy build/cache workflows;
- applications that benefit from server-side CDC/CAS deduplication while using
  a standard S3 interface;
- ZeroS3-aware clients that can additionally use chunk negotiation and delta
  transfer;
- single-node stores where explicit offline maintenance is acceptable.

It is not currently intended as:

- a multi-node highly available object-store cluster;
- a public multi-tenant cloud service;
- a complete AWS S3 replacement;
- an IAM/STS/KMS/policy platform;
- a Windows storage server.

## Compatibility contracts

### S3

The portable S3 contract is **ZeroS3 Core Client Profile v1**.

A conforming client can rely on the bucket/object/multipart, SigV4,
presigning, range, conditional, checksum, CopyObject, batch delete, and listing
behavior documented in [S3_COMPAT.md](./S3_COMPAT.md).

`GET /_zeros3/v1/info` advertises:

- `implementation: "zeros3"`
- `core_s3_profile: 1`

`zeros3 probe -endpoint URL` distinguishes a ZeroS3 endpoint from a generic
S3-compatible endpoint.

### ZeroS3-native protocol

The content-native protocol is separate from S3. It is used by `zeros3 sync`,
`replicate`, `repair`, and other ZeroS3-aware tooling.

- logical sync protocol: **v1**
- optional bulk chunk transport: **v2**
- native batches (`native_batch_version`): the default for `replicate -recursive`
  when both peers advertise them (DF22)
- ordinary S3 remains the compatibility fallback where documented.

The native protocol is specified in
[docs/ZEROS3_PROTOCOL.md](./docs/ZEROS3_PROTOCOL.md).

## Persistent format versions

Persistent formats are explicitly versioned, and a binary that does not
understand a required format must refuse the store instead of guessing.

| Format | Current version | Notes |
|---|---:|---|
| CDC | 1 | deterministic Gear/FastCDC-style boundaries; 16 KiB min, 64 KiB target, 256 KiB max |
| Manifest | 1 | immutable logical object description, bound by the SHA-256 of its bytes; encodings JSON, binary `ZMF2` (feature `manifestbin`) and compact binary `ZMF4` (DF71, feature `manifestbin4`, written by new stores: raw UUID/MD5, elided version, Unix-time creation, content-type table, derived length; readers accept all). A long list is a paged root `ZMF5` over a tree of `ZCN1` list nodes, which are CAS records (DF145, feature `manifestpages`; new stores, from 512 chunks, or 64 final chunks for an appended object; `ZEROS3_MANIFEST_PAGES=off` at creation keeps lists flat, `on` pages an older compact store) |
| Visibility journal | 1 framing | append-only, checksummed namespace authority; later record kinds remain versioned/fail-closed |
| Journal history | 1..2 | `journal/history.zjm` (`ZJM1`) names compressed segments `seg-*.zjh` (`ZJH1`, feature `journalseal`) by SHA-256; version 2, written with the first fold (DF144, feature `journalfold`), also names runs `run-*.zjr` (`ZJR1`): the net effect of a range, with archive rows (record type 13, valid only there) |
| Store format | 1..12 | feature floor recorded in `FORMAT.json`; 10 authority, 11 segments, 12 both; see below |
| Authority body record | 1 | optional content-keyed body (`bodies/<hh>/<sha256>.body`, magic `ZS3B`): pin, representation or delta |
| Grouped authority records | 1 | B9, feature `recgroup`: `bodies/groups/<seq>.zrg` (magic `ZRG1`), CRC-framed record and tomb frames, sealed by an index frame and `ZRGE` trailer; the latest frame of a content decides it, a content the log never names falls back to its record file; the native publication default since DF91 (`ZEROS3_RECORD_GROUPS=0` keeps record files on a store without `recgroup`) |
| Authority delta envelope | 1..5 | `ZS3D` (in-memory, up to 256 MiB; version 2 frame flags (DF16, `xd2`); version 3 adds residual copies, a COPY whose bytes are the base range plus a stored bytewise residual, chosen per frame only when smaller (DF25, `xd3`, written by default); version 4 adds LZRC frames (DF29, `xd4`); version 5 adds static programs, operations in Huffman-coded columns (DF135, `xd5`, written by default)), `ZW1` (windowed single base, any size), `ZW2` (ZW1 whose frame programs are restartable 128 KiB segments; the default for new windowed records) and `ZN7\x01` (windowed model container: float histories, quantized derivations). `ZH1` (DF138, `jhist1`) is a joint block: the edits of up to 128 versions as a tree over at most four outside bodies, named as the envelope of each of its members' records. `ZH2` (DF154, `hstack1`) is an edit stack: consecutive segments, each the edits of one version over the version of the segment before it, the first over an outside body |
| Store features | 1 | `FORMAT.json` records `zn7` for model containers, `zn7iq3s` for derived IQ3_S blocks, `hardcodec` for exact Brotli or LZ4 replay, `hardstream` for streaming Brotli recipes, `zw2` for segmented windowed deltas, `cxseek` for gzip/zstd recipes with a seek index, `cxreach` for zstd recipes that also carry per-block model reach, `packblk` for packs holding restartable records (pack codecs 2 and 3, B5), `canon` for B8 canonical streams, `recgroup` for grouped authority records and `exenorm` for normalized executable representations (kind 15) (B9). `remotepack` marks a store with offloaded cold pack bodies (DF22). `packlzrc` marks packs holding LZRC records (pack codecs 6 and 7, DF23). `packnum` marks packs holding numeric records (pack codec 11, DF139). `packtable` marks packs holding table records (pack codec 15, DF173). `packcode` marks packs holding code records (pack codec 17, DF193). `packstatic` marks packs holding static-column records (pack codec 10, DF135) and `xd5` version-5 delta envelopes and `ZW4` records (DF135). `xd2` and `xd3` mark version-2 and version-3 delta envelopes (DF16, DF25). `jhist1` marks joint edit histories (`ZH1` envelopes, DF138). `hstack1` marks edit stacks (`ZH2` envelopes, DF154). `source1` marks declared sources (representation kind 20, DF133). `volumes` marks a store that has held a sparse volume (DF140), `volextents` one whose volume maps have extents, row nodes or patches (DF148), `volumelog` one that has held a volume's flush log (DF149). `filetrees` marks a store that has held a file tree (DF150). `records` marks a store that has held a record collection (DF236). `manifestpages` marks a store that has held a paged manifest (DF145). Unknown required features cause an open to fail. `authority revert -all` clears the authority features once their records are retired; `packblk` stays. |
| Parquet recipe | 1..3 | Version 2 adds hard-codec pages. Version 3 adds exact streaming Brotli replay. Readers refuse unknown recipe versions. |
| SST recipe | 1, 2 | Version 2 adds exact LZ4 and LZ4HC blocks. |
| Representation object | 1 | optional immutable structured-representation description, magic `ZS3R` |
| Declared source recipe | 1 | `ZS3G` (DF133): literals, affine tables and seekable public generators, with a probe digest; MT19937 states every 512 KiB are components of the representation |
| Declared source request | 2 | version 2 adds edits: a `ZW1`-`ZW4` delta over the source's bytes, stored as an ordinary delta of depth 1 (DF136); no new persistent format |
| Representation root | 1 | optional per-manifest sidecar naming a representation, magic `ZS3T` |
| Pack | 1 | immutable packed CAS records and index; record codecs raw, deflate, restartable blocked (2) and its dictionary (3), pages of a reference constructed from the pack's own repeats (8) and records relative to it (9, DF132, feature `packref1`, read only since DF137), and the two-level form that replaced them: static pages (12), a context of recurring phrase sequences (13) and records relative to both (14, DF137, feature `packref2`), whose pages after the first may be units of 8 KiB coded against it (16, DF194, feature `packref3`); a pack may hold several references, each for the records up to the next (joined packs, DF159, feature `packjoin1`); footer version 3 (DF130, feature `packroot1`, written by new stores for packs of raw records) names the pack by the SHA-256 of a version 3 header and its index instead of the whole body |
| Segment | 1 | open pack-v1 prefix (`segments/<seq>.seg`) holding small chunk and manifest records; sealed into an ordinary pack |
| Remote pack body | 1 | DF22: `REMOTE.json` (endpoint, bucket, prefix, region; no secret), sidecar `<id>.remote` (object key, extent, object SHA-256), sparse stub with header magic `ZSRB`; bundles `bundles/<sha256>.zrb` end with a JSON member table, its length and `ZSRBNDL1`. DF23: optional sidecar fields `read_index_bytes`/`read_index_sha256` name a `ZSRI` read index stored at stub offset 16; `remote-cache/` (`pages`, `index` with magic `ZRC2`; `*.rpc` before DF165) is disposable, and either build discards the files of the other |
| Managed remote repository | 1 | DF38: store feature `remotemanaged`; local `REMOTE-MANAGED.json` (role owner/reader/artifact, owner fence, location binding, collection hold); remote `meta/registry.json` (sealed canonical JSON, generation chain, owner epoch, root list, release tombstones; conditional writes only) and immutable root manifests `meta/roots/<backup-id>.zbr` (magic `ZS3BKRT1`, sorted 73-byte entries, SHA-256 trailer); backup artifacts `INVENTORY` (`zeros3-backup-inventory 1`), `ROOT.zbr`, `BACKUP.json` |
| Planned handoff | 1 | DF142: `HANDOFF.json` (sealed canonical JSON: state `sealed`, `handed-off`, `staged` or `owner`, handoff ID, epoch, store ID, directory identity, tree digest), never part of a backup; feature `handoff1` fences a source from its seal on and a staged copy until the commit; `NEWDIR.handoff` is the staging directory. DF183: a serving process can do the whole move (`-endpoint`); records and format are the same |
| Pack protection set | 1 | DF141, optional, no store feature: `PROTECT.json` (geometry, domains, owner token and its own inode), set files `<pack id>.k<k>m<m>s<slice/4096>.<first column>.zps` (magic `ZSPSET1`, a sealed digest catalog at both ends, trailer `ZSPSEND`) under `protect/` or `<domain>/zeros3-protect/<set>/`; `DOMAIN` and `OWNER` name a domain and the store that may write there; a domain in `PROTECT.json` may carry a `group` (DF159). Older builds ignore all of it and leave sets stale. Covers sealed packs; the generation below covers the rest |
| Metadata generation | 1 | DF156, in the domains of a protection set: `<set>/meta/gen-<seq>.zpg` (sealed JSON root), metadata packs as set files beside it, table pieces `ZPT1`. `PROTECT.json` is version 2 where they are kept, which builds before DF156 refuse; version 1 keeps packs only. DF201: without domains in `protect/meta` of the store (`PROTECT.json` version 3), without packs; `protect/FORMAT.json` is the second copy of that file with its SHA-256. It mends the store's own files in place. DF233: a store with a remote is covered too (its stubs, sidecars, `REMOTE.json`, `REMOTE-MANAGED.json` are files of the table); no format change. No store feature: no reader of the store needs them |
| Recovery plan | 1 | DF235: `zeros3-recovery-plan` JSON with its own SHA-256 (`sha256` over the plan with that field empty); a file of the operator, kept with the copies; `NEW.recovering/RECOVERY.json` names the plan of a staged restore. No store knows it |
| Recovery file | 1 | DF201, for archives and any kept file: the set file format (`.zps`, `ZSPSET1`) with the SHA-256 of the file as id; k up to 16, m up to 4, slices of 4 KiB that grow above 512 MiB. No store knows it |
| Snapshot descriptor | 1 | immutable namespace snapshot descriptor |
| Transaction | 1 | journal frames of type 14, `ZJT1`: changes of many objects that count once the last part is read (DF188, feature `objecttxn`, from the first transaction on). With generations of trees and volumes (DF204, feature `roottxn`) also rows of kind 16, and an intent `journal/roots-<uuid>.zrp`, magic `ZRP1`, while one is under way |
| Object versions | 1 | no record of its own: `versioning` in a bucket's creation record, repeated when it begins to keep versions for S3 clients, and history rows whose version ID is their manifest's UUID; a delete marker is such a row of an empty object of type `application/x-zeros3-delete-marker`. Store feature `objectversions` (DF196) |
| Change feed | 1 | no record of its own: it reads the journal. A cursor is `zc1.` and base64url of the store ID, 8 bytes of the first frame's digest, an offset, a sequence, an index and a CRC (DF224); abort frames (type 7) also name bucket and key, which replay ignores |
| Lifecycle rules | 1 | no record of its own: `lifecycle` in a bucket's creation record, repeated with every change (the rules in the JSON of the AWS command line; empty: none), and in the bucket rows of checkpoints. Store feature `objectlifecycle` (DF203); rules with Transition or NoncurrentVersionTransition add `lifecycletransition` (DF241) |
| Generation rules | 1 | DF241: `GENERATION_RULES.json` beside the store (format `zeros3-generation-rules`, the rules and their SHA-256), written durably; no root, frame or feature names it, so older builds keep every generation. Plans are `zeros3-generation-plan` JSON, files of the operator. Part of handoffs, recovery plans and metadata protection |
| Snapshot catalog | 1 | root `ZSCR` over map nodes `ZSN1`, which are CAS records (DF182, feature `snapcatalogs`; new stores, from 32 objects; `ZEROS3_SNAPSHOT_CATALOGS=off\|on`); its portable form is the descriptor |
| Full snapshot bundle | 1 | `.zs3b`, magic `ZS3BNDL1` |
| Delta snapshot bundle | 1 | `.zs3d`, magic `ZS3DLTA1` |
| Volume root | 2, 3 | `volumes/<uuid>/<generation>.zvr`, magic `ZS3VROOT`; map nodes `ZVN2` and overlay runs `ZVR2` are CAS chunks (DF148). Version 1 (`ZVN1`, `ZVR1`, DF140) is read, kept and patched. Version 3 (DF176, feature `volnotes`) is version 2 with a note, a JSON object of at most 2 KiB; only a generation that has one is written so |
| Volume flush log | 1 | `volumes/<uuid>/<generation>.zvl`, magic `ZS3VLOG1`, records `ZVLR`: edits flushed after that generation (DF149) |
| Volume bundle | 1 | one volume generation, full or against a base, magic `ZS3BVOL1` (DF140) |
| File tree root | 1, 2, 3, 4 | `filetrees/<uuid>/<generation>.zft`, magic `ZS3FTREE`; map nodes and overlay runs `ZFN1` are CAS chunks; feature `filetrees` (DF150). Version 2: extents may be woven, feature `treeweave` (DF162). Version 3 (DF197, feature `treemeta`): special files and extended attributes; a flag byte says whether extents may be woven. Only a tree that has or had one is written so. Version 4 (DF208, feature `treemerge`): a list of merged trees; only of a tree that took a generation of another one over its own |
| File tree bundle | 1 | one tree generation, full or against a base, magic `ZS3BFTR1` (DF150) |
| Record collection root | 1 | `records/<uuid>/<generation>.zrc`, magic `ZS3RECRT`; map nodes `ZRN1` (rows: a key, a value inline or its chunks) are CAS chunks; feature `records` (DF236) |
| Record collection export | 1 | magic `ZS3RECX1`: a header line, then nodes, chunks and roots, each once, and `ZS3RECXE` with the SHA-256 of all before it (DF236) |
| Archive | 1 | a tar whose first member is `zeros3-archive/README.txt`, the format's own text: many roots over one record set, alone or against base archives named by ID (DF158); a scope's retained versions are a `history` root (archive feature `history`, DF187), which older builds refuse; generations of record collections are `records` roots (record kind 6, archive feature `records`, DF243) |

### Store format levels

`FORMAT.json` advances only when a feature requires a newer reader:

| Store format | First feature requiring it |
|---:|---|
| 1 | loose CAS / base store |
| 2 | raw immutable packs |
| 3 | compressed pack records |
| 4 | persisted history-prune records |
| 5 | warm/cold physical tier roots |
| 6 | optional structured representation roots (`store/representations/roots/`) |
| 7 | Model kind 8 (Safetensors/GGUF); older format-6 binaries refuse the store |
| 8 | SST kind 9 / Parquet kind 10; Model-only format-7 binaries refuse the store |
| 9 | DEX kind 11 / CLR kind 12; format-8 binaries refuse the store |
| 10 | content-keyed authority bodies (store without segments); every binary without authority refuses the store |
| 11 | small-object segments and inline manifest records; every older binary refuses the store |
| 12 | authority bodies on a store that also has segments (10 and 11 are not cumulative) |

Level 6 is raised (together with the level-5 tier roots, if the store has none
yet) immediately before the first representation root is published, and only
then. Opening a store with a newer binary, or running with
`-representations` off, shadow or prefer without publishing a root, does not
change the level. Binaries that predate level 6 refuse a level-6 store at open.

Level 11 is raised (together with the level-5 tier roots, if the store has none
yet) immediately before the first segment file is created, which the default
small-object policy does on the first known-size PUT below 1 MiB or the first
small manifest. `ZEROS3_SMALL_OBJECT_STORAGE=off` keeps new writes loose and
never raises it; a store already at level 11 stays there. Binaries without
level 11 refuse such a store at open.

Model publication raises level 7 only after its exact proof and before publishing
the root, including a Model nested below another kind. A crash may leave level 7
without a published accelerator. Binaries supporting only level 6 refuse local
opens and maintenance; compatible servers still accept older wire clients.
Portable bundles carry ordinary content without optional roots or their floor.

SST/Parquet publication raises level 8; this build retains Model and every earlier
decoder. Level-7 binaries refuse a level-8 store before opening its journal.
Unsupported producer layouts fall back to CDC; enabling a mode is not itself an upgrade.

Managed publication raises level 9 only after exact proof, including managed children
below another kind. Creation uses bounded source windows and staged references, with
a 32 MiB source limit; inputs outside supported structural/work limits retain ordinary
CDC storage. Default mode remains off. All earlier decoders remain available.

Authority (`zeros3 authority migrate -apply`) raises level 10, or 12 when the store
already holds segments, durably before the first body record exists; a binary that
predates authority never accepts 10 or 12. Stores that never run migration keep their
level. `FORMAT.json` records `required_level`, the level the store needs without
authority. `zeros3 authority revert -all` re-materializes and verifies every object's
CDC chunks, retires the records dependents first, and only when none remains lowers the
store to `required_level` and removes `bodies/`; it never lowers the level while a record
exists. Default migration keeps the newest version of a history in CDC
(`-order newest`); `-archive` makes the oldest versions bases and drops the read-cost
gates (hybrid admissions are refused below 0.5x CDC whole-object throughput or above
4x CDC 4 KiB amplification). `authority migrate` bounds its parallelism (`-workers`, default 2,
also GOMAXPROCS): about 30 MiB of resident memory per worker on a 1 GiB base; the anchor table
of a windowed delta is capped at 16 MiB, so resident memory stays flat above 1 GiB (98 MiB at
a 2 GiB base, three versions). `-hard-codecs` (archive use) lets the structured analysis replay
Brotli (qualities 5-9) and LZ4_RAW Parquet pages and LZ4 / LZ4HC SST blocks exactly; reading
such a file re-runs the page encoder. Hard replay requires explicit opt-in.
ZN7 containers decode their windows concurrently
(`ZEROS3_ZN7_WORKERS`, default min(4, GOMAXPROCS)). Physical
reclamation of the retired CDC copies is `gc -apply`, `repack -apply -recompress`, `compact`.
A range read of a `ZS3D`, `ZW1` or `ZW2` delta runs only the delta operations (for `ZW2`, the program
segments) that produce the range,
requesting each COPY source interval once from its base, recursively; programs are authenticated
by their CAS pieces and bases by their own records. Frames a read covers whole are reconstructed and
checked against their stored digests, as are proofs and deep verification. Delta blobs are split into
pieces at header, program and table boundaries (no format change).

Apart from `authority revert -all` the version never decreases automatically.

A store may remain at an older level indefinitely if it never uses a feature
that requires a newer one.

## Upgrade and downgrade posture

### Upgrade

Current binaries open supported older store-format levels and continue using
their existing data. A feature that requires a newer store format raises the
format **before** publishing state that an older reader could misinterpret.

Normal upgrade procedure:

1. stop the existing server cleanly;
2. keep a filesystem-level backup or verified portable snapshot bundle for
   important data;
3. start the newer binary against the store;
4. run `zeros3 doctor` or `zeros3 verify`;
5. only then use features that advance the store format.

The full upgrade workflow is documented in
[docs/OPERATIONS.md](./docs/OPERATIONS.md).

### Downgrade

Downgrade is not a supported migration mechanism.

If a newer feature has raised `FORMAT.json`, older binaries that do not
understand that format are expected to refuse the store by design.

To move data to an older or otherwise separate store, use logical export/
transfer primitives supported by both sides rather than editing
`FORMAT.json`.

## Pre-1.0 compatibility policy

Before 1.0:

- persistent formats remain explicitly versioned and must fail closed;
- an incompatible persistent-format change requires a new version;
- the Core Client Profile version must change if its portable S3 contract
  changes incompatibly;
- the ZeroS3-native protocol must advertise/version incompatible changes;
- documented CLI and JSON surfaces may still evolve before 1.0;
- no promise is made that every experimental/admin flag will be frozen.

The project should prefer additive evolution and backward-readable formats where
that stays simple, but compatibility is not allowed to force unsafe or
duplicative architecture.

## Durability and recovery boundary

ZeroS3's logical visibility boundary is the durable namespace/journal commit.
Chunks, packs, and manifests may be durably staged before that boundary; a
failed request can therefore leave unreachable immutable data, but must not
publish a partial object.

Online maintenance (`serve -maintenance`) adds no persistent format: it writes
ordinary packs and only unlinks files. Two directory flocks coordinate processes of
this build (writers on `chunks/`, readers on `journal/`); older binaries ignore them.

An owner open never cuts acknowledged history or skips an unusable namespace
checkpoint. The ack watermark (`journal/visibility.ack`) records the
acknowledged end of the journal before each acknowledgement, so an interrupted
write past it is moved to `journal/quarantine/` and the store opens: in the
boot that wrote the watermark, and after a host restart only with
`ZEROS3_JOURNAL_WATERMARK=sync` (one extra fsync per group commit). Damage at or
below the watermark, a frame-boundary cut included, refuses; so does damage
the watermark cannot prove unacknowledged, which includes an interrupted write
found after a host restart in the default lazy mode. `zeros3 journal inspect`
explains a refusal and `zeros3 journal salvage` is the only repair (explicit
cut, original kept). FB-01's 50-56% refusal figure is the share of X14 trials
with an injected torn final group that refused: it is conditional on that
injected fault, not a probability for real crashes. Recovery depends on the watermark:
after an older build has written to the store it lags until this build opens
the store again (`testing-harnesses/foundational/FB-01/`, `FB-01R/`).

The implementation and tests cover deterministic crash injection broadly and
real process termination on selected ingest/import paths. They do **not** claim
comprehensive hardware power-loss, faulty-device, kernel-fault, or distributed
failure testing.

Operational validation can use:

```sh
./zeros3 doctor -store ./zeros3-data
./zeros3 verify -store ./zeros3-data
./zeros3 verify -store ./zeros3-data -deep
```

## Security boundary

Current ZeroS3 intentionally has a narrow security model:

- SigV4 authentication with one configured static access-key/secret pair;
- optional TLS using Go's standard HTTP/TLS server;
- no IAM, STS, ACL, bucket-policy engine, KMS, or object encryption;
- no server-side peer discovery;
- replication/repair peers are explicitly configured by the caller.

Do not expose the example credentials from the README beyond local testing.

## Documentation map

- [README.md](./README.md): project overview and quick start
- [S3_COMPAT.md](./S3_COMPAT.md): exact ordinary-S3 contract
- [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md): storage model and invariants
- [docs/OPERATIONS.md](./docs/OPERATIONS.md): running, backup, recovery, maintenance
- [docs/ZEROS3_PROTOCOL.md](./docs/ZEROS3_PROTOCOL.md): ZeroS3-aware protocol
- [docs/BENCHMARKS.md](./docs/BENCHMARKS.md): current and historical measurements
- [BUNDLE_FORMAT.md](./BUNDLE_FORMAT.md): portable full/delta snapshot formats
- [STDLIB.md](./STDLIB.md): zero-dependency implementation notes
- [testing-harnesses/README.md](./testing-harnesses/README.md): black-box validation