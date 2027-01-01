# ZeroS3 native protocol

ZeroS3 exposes a small content-native protocol under the reserved
`/_zeros3/` namespace in addition to its ordinary S3 surface.

This protocol is separate from S3 and exposes ZeroS3's logical chunk model to
clients that need delta upload, ZeroS3-to-ZeroS3 replication, peer repair,
snapshot orchestration, or structural inspection. Ordinary S3 clients do not
need to implement it.

For ordinary compatibility, see [../S3_COMPAT.md](../S3_COMPAT.md).

## Protocol principles

The native protocol follows five rules:

1. **Logical content only.** Wire identities are SHA-256 plus logical length;
   packs, offsets, codecs, and tiers never appear.
2. **Ordinary object result.** A successful native commit produces the same
   kind of object root/manifests used by normal PutObject.
3. **Explicit discovery.** Clients must discover version/capability support
   before using optional behavior.
4. **Fail closed on version mismatch.** Protocol/CDC/hash identifiers must
   match the supported contract.
5. **Same authentication boundary.** Native endpoints use the same SigV4
   header authentication as the S3 server.

Current identifiers:

```text
logical protocol: 1
CDC:              gear-v1
hash:             sha256
optional bulk:    2
```

## Discovery

```text
GET /_zeros3/v1/info
```

Response JSON currently has this shape:

```json
{
  "protocol": 1,
  "cdc": "gear-v1",
  "hash": "sha256",
  "delta_sync": true,
  "max_hashes_per_batch": 1024,
  "max_batch_bytes": 262144,
  "max_chunk_bytes": 262144,
  "implementation": "zeros3",
  "core_s3_profile": 1,
  "bulk_protocol_version": 2,
  "max_bulk_chunks": 4096,
  "max_bulk_bytes": 67108864,
  "declared_source": 1,
  "append_write_offset": true,
  "append_window": 64,
  "operation_window_seconds": 86400,
  "snapshot_create_id": true,
  "export": ["snapshot", "volume", "tree"],
  "compose": 4, "patch": 1, "transaction": 2, "stage": 1, "root_transfer": ["volume", "tree", "snapshot", "history"], "capture": 4, "derive": 1, "pool": 1, "owners": 1,
  "ranges": 1, "tree_objects": true, "tree_api": 2, "tables": 1, "arrays": 1, "images": 2, "actions": 1, "lifecycle": 1, "generation_lifecycle": 1, "views": 2, "dataset": 1, "corpus": 1, "packages": 1, "checkpoint_groups": 1,
  "volume_api": {"version": 1, "max_io_bytes": 8388608, "max_handles": 256, "max_writers": 16, "max_ttl_seconds": 3600,
    "edits": ["write", "zero", "discard", "resize", "flush", "publish"], "writers_per_volume": 1}
}
```

The bulk fields are additive and optional. A client talking to an older
ZeroS3 server must treat absent bulk fields as "v1 per-chunk transport only."

`host` (DF240; not below an owner's prefix) says what the server may use and lends: `cpus` (GOMAXPROCS, which follows a
cgroup's CPU quota), `memory_bytes` and `memory_from` (`gomemlimit`, `cgroup`, `physical` or `unknown`: the least of them),
`lendable_workers`, `lent_workers`, and counts since the start: `lent_blocks`, `declined_s3`, `declined_busy`, `declined_memory`.
`patch_max_bytes` (DF240) is the longest patch a compose request takes; absent: 1073741824.

A generic S3 endpoint is not expected to implement this path.

The built-in:

```sh
zeros3 probe -endpoint URL
```

uses discovery to distinguish ZeroS3 from generic S3.

## Authentication

Every native request passes through ZeroS3's normal SigV4 header verifier, so
there is no separate native-protocol credential format.

A client should sign:

- the exact HTTP method;
- raw path;
- query string;
- host;
- payload hash/sentinel as required by the request.

The current built-in clients reuse the same canonicalization/signing
implementation as the server.

Native JSON errors use:

```json
{
  "code": "ErrorCode",
  "message": "human-readable detail"
}
```

rather than S3 XML errors.

## Chunk descriptor

The common logical descriptor is:

```json
{
  "sha256": "64-lowercase-hex-digits",
  "length": 65536
}
```

Requirements:

- digest decodes to exactly 32 bytes;
- length is 1..262144;
- the digest names the **uncompressed logical bytes**;
- the same digest may not be declared with conflicting lengths.

## Object descriptor

```text
GET /_zeros3/v1/object?bucket=<B>&key=<K>
```

The key travels as a query value rather than a raw path segment.

Response:

```json
{
  "protocol": 1,
  "cdc": "gear-v1",
  "hash": "sha256",
  "bucket": "models",
  "key": "checkpoint.bin",
  "version_id": "<manifest UUID>",
  "size": 134217728,
  "etag": "<etag>",
  "content_type": "application/octet-stream",
  "metadata": {
    "example": "value"
  },
  "chunks": [
    {"sha256": "...", "length": 65536}
  ]
}
```

`chunks` is ordered and includes occurrences. If a logical chunk appears
twice in the object, it appears twice in the descriptor.

`version_id` identifies the immutable manifest revision described by the
response.

## v1 negotiation

```text
POST /_zeros3/v1/negotiate
Content-Type: application/json
```

Request:

```json
{
  "protocol": 1,
  "cdc": "gear-v1",
  "hash": "sha256",
  "chunks": [
    {"sha256": "...", "length": 65536}
  ]
}
```

Limits:

- at most 1024 descriptors per request;
- encoded JSON body bounded to 256 KiB;
- each logical chunk length at most 256 KiB.

Response:

```json
{
  "missing": [
    "<sha256-hex>"
  ]
}
```

`missing` contains normalized, de-duplicated digests not currently available
in the destination CAS, preserving first-seen request order.

Negotiation is read-only and safe to retry.

## v1 chunk fetch

```text
GET /_zeros3/v1/chunks/<sha256-hex>
```

The response body is the raw logical chunk bytes.

A correct client must verify:

```text
SHA-256(response body) == requested digest
```

before trusting or publishing the bytes.

The built-in replication/repair client does this independently of the source.

## v1 chunk upload

```text
PUT /_zeros3/v1/chunks/<sha256-hex>
```

The request body is one raw logical chunk.

The server verifies the body against the path digest before durable
publication.

Successful JSON response:

```json
{
  "sha256": "<normalized digest>",
  "length": 65536
}
```

Uploading an already-present correct logical chunk is idempotent.

Chunk upload alone does **not** make an object visible.

## v1 commit

```text
POST /_zeros3/v1/commit
Content-Type: application/json
```

Request:

```json
{
  "protocol": 1,
  "cdc": "gear-v1",
  "hash": "sha256",
  "bucket": "models",
  "key": "checkpoint.bin",
  "content_type": "application/octet-stream",
  "metadata": {},
  "chunks": [
    {"sha256": "...", "length": 65536}
  ],
  "expect_absent": false,
  "expected_etag": ""
}
```

The chunk list is the complete ordered occurrence list for the object, not the
unique set.

Before committing, the destination validates that required logical chunks are
available and consistent.

The commit builds/publishes an ordinary immutable manifest and current object
root. After success, GET/HEAD/ListObjectsV2/verify see an ordinary S3 object;
there is no persistent "synced object" type.

Response:

```json
{
  "bucket": "models",
  "key": "checkpoint.bin",
  "version_id": "<manifest UUID>",
  "etag": "<etag>",
  "size": 134217728
}
```

### Safe-mode preconditions

The commit request includes two mutually meaningful safety fields:

- `expect_absent`: require no current destination object;
- `expected_etag`: require the destination current ETag observed during
  planning.

Built-in sync/replication uses these to avoid silently overwriting a concurrent
destination change.

The precondition is enforced at the same locked namespace commit boundary used
by ordinary conditional writes.

### Idempotent commit (`if_unchanged`)

An optional `"if_unchanged": true` asks for the idempotent commit. When the
destination's current version is equivalent to the one being committed, the
server writes nothing (no manifest, fsync or journal record) and returns that
version with `"unchanged": true`. Equivalence is the whole-object SHA-256,
size, content type and user metadata; an ETag is never part of it, since a
multipart ETag differs from the same bytes' single-part ETag. The check runs
before the manifest is written and again under the commit lock, before
`expect_absent` and `expected_etag`, so `expect_absent` with `if_unchanged`
means "keep an equivalent object, refuse anything else".

Servers that honour it advertise `"commit_if_unchanged": true` in `/info`.
Older servers ignore the field and publish as usual. Without the field a commit
publishes a new version, as before.

### Snapshot witness (`witness_snapshot`, `witness_session`)

An optional `"witness_snapshot": "<snapshot id>"` makes the commit first read
that snapshot on this server: through the snapshot session named by the
optional `"witness_session"` while it still matches the snapshot file (as a
snapshot describe naming the session does), otherwise by a full validated read.
The read happens after request validation and before any chunk is read, any
precondition is checked or anything is written. If it fails, the server writes
nothing and answers 409 with code `SnapshotWitnessFailed`. A same-store
namespace restore uses it to prove that the snapshot still existed after the
previous entry finished, without a separate request.

Servers that honour it advertise `"commit_snapshot_witness": true` in `/info`.
Clients send the fields only to such servers, since an older server would
ignore them.

## Append

```text
PUT /_zeros3/v1/append?bucket=B&key=K
x-amz-write-offset-bytes: N
x-zeros3-append-id: ID          (optional, 1 to 128 bytes)
x-zeros3-append-after: M ID0    (optional: offset and id of the append before this one)
```

adds the body to the object, with the contract of PutObject at a write offset
([S3_COMPAT.md](../S3_COMPAT.md#putobject-at-a-write-offset-append)). A server that
supports it advertises `"append_write_offset": true`. A client must check that
before it uses the header on an ordinary PutObject, which an older server would
treat as a replacement. The native path is safe either way: an older server answers
404 and changes nothing.

An append names the size it extends, so it is applied at most once while the object
only grows. What a lost reply leaves open is whether it was applied. With an id,
sending the same request again answers that: if the object is still the result of
that append (same key, offset, id and bytes), the answer is the 200 of the first
attempt, whatever `If-Match` says, and nothing is written. The id is kept in the
object's manifest UUID, so the answer survives a restart and needs no session, table
or expiry. It is gone once anything else changes the object; the retry then gets
`InvalidWriteOffset` or `PreconditionFailed`, and the client has to look at the
object. Send `If-Match` as well: it refuses a retry against another object that
happens to have the old size. While an attempt with the same id still runs, the
answer is 503. An [operation ID](#operation-receipts) has none of these limits and
replaces the append id; a request carries one or the other.

A server that advertises `"append_window": W` lets a client have up to W appends of
one object under way. Each but the first names the append directly before it in
`x-zeros3-append-after` and carries an id itself. It is applied only directly after that
append, whatever order the requests arrive in; the server holds it for up to 10 seconds
until then. It is answered 400 `InvalidWriteOffset` if that append does not come, or if
the object at that offset is the result of another one, even one of the same length. So
after a refusal nothing that was sent behind it is applied. The server may publish several
such appends as one version of the object; each reply still carries the size and ETag that
the object has with that append as its last. 503 means that too many appends wait: send it
again. The header works on PutObject at a write offset as well. An older server ignores it and
refuses an append that comes early.

With several appends under way, replies can be lost for more than one. The id then
identifies only the last append that was applied. Wait for the open requests to end and ask for
the object's size: the append that ends there is sent again, and its 200 also covers those
before it; those behind it were not applied.

The append named in `x-zeros3-append-after` may also be an [operation](#operation-receipts):
give its offset and operation ID. An operation itself names no append before it, and is the last
append in the version it makes, because that version is its receipt.

`zeros3 append FILE|- s3://bucket/key` uses the path. A batch with none beside it is an
operation of its own (append ids on a server without them); while more input is waiting it
keeps up to 8 full batches under way, with append ids. It sends `If-Match` with its first append,
and nothing to a server that does not advertise appends.

## Operation receipts

A client can name one mutation of one key with an ID that it mints and keeps. The
same request sent again, by a retry or by another process hours later, gets the
result of the first attempt and changes nothing, although the object may have been
overwritten, appended to or deleted since, and the server restarted, moved
(`zeros3 handoff`) or restored from a full copy.

```text
x-zeros3-operation-id: 019b4a33-5b1c-7f0e-9c55-0f6d3c1b2a77     (a UUIDv7, lower case)
```

goes with PutObject (also at a write offset, and at `/_zeros3/v1/append`), CopyObject,
CompleteMultipartUpload and DeleteObject, and with a [transaction](#transactions). In a v1 commit, and in each entry of a v3
commit batch, it is the field `"operation_id"`. A server that supports it advertises
`"operation_window_seconds"`. **An older server ignores the header and may apply a
retry twice**: check `/info`, or that the reply carries `x-zeros3-operation`. Any other
mutation with the header is refused (501), so nothing takes it for a guarantee that
does not exist.

The reply says what happened in `x-zeros3-operation` (in a commit reply also
`"operation"`):

| Value | Meaning |
|---|---|
| `applied` | this attempt did it |
| `replayed` | an earlier attempt did it; status, `ETag`, size and version are that attempt's |
| `no-change` | nothing had to change (DELETE of an absent object, an empty append, a commit with `if_unchanged`), so nothing is remembered |
| `not-applied` | with an error: neither this nor an earlier attempt was applied |
| `unknown` | with an error: the server cannot tell |

- **Preconditions** (`If-Match`, `If-None-Match`, `expected_etag`, the write offset) are
  judged when the operation runs, not when it is replayed.
- **Other parameters.** A replay is checked against what was committed: length, content
  (MD5, for an append the bytes at the offset), content type, metadata, chunk list. If
  they differ the answer is 400 `IdempotencyParameterMismatch`. The body of a retry is
  read and hashed, not stored. An ID belongs to its key, and for a copy also to its
  source: elsewhere it names another operation.
- **Window.** An ID that the store does not hold runs only until 24 hours after its
  mint time, by the server's clock. After that the answer is 409
  `OperationReceiptUnavailable` and nothing runs: the receipt may have been pruned. The
  client then has to look at the object. A receipt that the store still holds is
  answered at any age. An ID from more than 15 minutes in the future is refused.
- While an attempt still runs, another one gets 503 `SlowDown`.
- Only success is remembered. After a refusal the same ID can be used again.

```text
GET /_zeros3/v1/operation?bucket=B&key=K&id=ID[&copy-source=/B2/K2]
```

reports `state` (`applied`, `not-applied` so far, `in-progress` or `unknown`) with the
version, ETag, size and commit time of an applied one, and changes nothing.

**What it costs.** The receipt is not a record. The manifest UUID of the new version
(for a DELETE, the ID of the archived version) carries a digest of store, key and
operation ID, so it is written by the mutation's own journal frame, and expires with the
version. History prune keeps such versions until their operation can no longer be
retried (24 hours and 15 minutes), also with `-keep-last 0`. The version an append
replaces is not kept; its receipt is found in the journal, of which a restarted server
reads the last 64 MiB once if it is asked. If that does not reach back far enough, the
answer is `unknown`, never a second application. Receipts belong to the store: bundles,
snapshots and replication carry objects, not receipts. Do not let a build without
receipts append to the store within the window: it would not mark what it replaced.

`zeros3 sync -operation-id ID` and `zeros3 append -operation-id ID` make a whole command
repeatable: run again with the same ID and input, they find what was applied and
continue from there. `zeros3 operation new` prints an ID, `zeros3 operation status
s3://bucket/key ID` asks.

## Basic client flow

For a local file:

```text
1. GET /_zeros3/v1/info
2. run CDC v1 locally
3. build ordered + unique chunk descriptor sets
4. POST /v1/negotiate in bounded batches
5. PUT only missing chunks
6. POST /v1/commit with the complete ordered chunk list
```

The unique set is an optimization for transfer. The commit always describes the
full logical object sequence.

## Generic-S3 fallback

The built-in `zeros3 sync` can fall back to ordinary PutObject when the target
does not advertise compatible ZeroS3 discovery.

That fallback transfers the whole object and does not use native chunk
negotiation. It follows an HTTP answer only: when discovery gets no answer at
all (refused, reset or timed out after its retries), the sync fails instead,
since the endpoint may well be ZeroS3 and an unconditional whole-object PUT
would bypass the destination precondition.

### Client retries

The built-in client retries a request only when repeating it cannot change what
the destination publishes: discovery and other reads, chunk negotiation, v1
chunk PUTs, bulk fetch and upload frames (the digest is the operation's
identity), native appends (see [Append](#append)) and the v3 `describe` and `negotiate` batches. Such a request is sent
at most three times, after a transport error, a reply cut short, or status 429,
500, 502, 503 or 504, with full-jitter backoff of about 100 and 200 ms.

A v1 commit to a server with [operation receipts](#operation-receipts) carries an
operation ID and is resent like the requests above: the answer is the outcome of the
first attempt, whatever happened to the object since. To another server a v1 commit
is never resent. When its reply is lost, or is a 502, 503 or 504 that
may come from a proxy after the commit ran, the client reads the destination
descriptor: if it shows exactly the committed chunk list, type and metadata and
the commit's precondition (absent, or the expected ETag) no longer holds, the
commit is reported applied; otherwise the outcome is reported unknown. A commit
without a precondition is always reported unknown.

A v3 commit window whose reply is lost is settled the same way: one `describe`
finds the objects the destination already holds as committed, and each of the
others is committed once more on its own under the precondition the window first
observed, never a refreshed one. So nothing is published twice, and a newer
object of another writer is a conflict, not overwritten. An authority import is
resent like a read: the destination answers a repeated import without a second
version. After a 500, 502 or 504 a namespace batch is resent under its token to
learn what the first attempt did; it is not assumed to have done nothing.

A third-party client may adopt the same pattern:

```text
try ZeroS3 discovery
   |
   +-- compatible -> native delta path
   |
   +-- not ZeroS3 -> normal S3 PutObject
```

This is the recommended integration model for a client that should work with
both ZeroS3 and generic S3 endpoints.

## Remote replication

ZeroS3-to-ZeroS3 replication is orchestrated by the client rather than by one
server connecting directly to the other.

The relay process talks independently to source and destination:

```text
source /info + /object
          |
          v
client computes destination missing set
          |
          +--> source chunk fetch
          +--> destination chunk upload
          |
          v
destination /commit
```

Neither server is configured with the other server's credentials, and neither
server needs to make outbound requests.

After commit, the destination is an ordinary S3-visible object.

Recursive namespace replication adds client-side ListObjectsV2 enumeration.
When both peers advertise native batches (`native_batch_version`), it describes,
negotiates and commits objects in bounded batches and streams their missing
chunks; this is the default since DF22 (`-protocol3=false` keeps the per-object
pipeline). A peer without native batches, and any batch window that fails, use
the same per-object pipeline, so one failing object fails only itself.

The client reads the destination through the same `/object` describe it reads
the source through (in place of a HEAD), and compares the two by object
SHA-256, size, content type and metadata, never by ETag. One run asks each
endpoint's `/info` once. By default a rerun still publishes a new version of
every object; `replicate -if-unchanged` leaves an equivalent destination
object alone (no negotiation, no commit), and when either identity is unknown
it commits with `if_unchanged` and lets the destination decide. Create-only
runs (fork, snapshot restore) refuse a destination with other content even
when its ETag matches; with an identity unknown they commit with
`expect_absent` and `if_unchanged`.

### Authority closure framing

The `ZS3C` version 1 closure requires the destination to support the advertised
record forms, codec features, store format and dependency depth. The closure
capability check selects materialization when any requirement is missing.
Negotiated export derives the requirements from the records it will send and
checks them before writing the first frame byte.

The closure reader checks that records are unique and ordered bases first. A
thin frame can omit a base already held by the destination. The receiver checks
that the held base matches the declared size and fits the dependency depth before
staging components. It verifies component digests and the frame trailer, then
reconstructs each new record and verifies its logical SHA-256 before publication.
After an interrupted read the receiver discards pending staging files. A retry
can reuse components that were already durable.

`replicate -authority-closure` opts into native transfer when both ZeroS3
peers advertise it and the frame plus import header cost less than the missing
CDC payload. The SigV4-signed export request binds the source manifest version
and advertises the destination's decoder capabilities. The client can offer the
current authoritative content at the destination key as a base. It can also
offer up to 96 exact component digests physically present at that key. The
receiver independently proves reconstruction using the components it holds. Outdated
source identity fails the transfer. Older peers, unsupported forms, uneconomical
frames and missing destination dependencies use the existing CDC replication path.

For single-object replication, an additional `-authority-base s3://BUCKET/KEY`
can name a prior object already present in the destination bucket. The client
queries that key with the same destination credentials, using
`closure=1&closure-bases=1` on the signed object descriptor request. The
descriptor can include up to eight authority bases reachable from the named
object. This supports a compressed archive whose shared decoded stream is a
dependency of the prior object. The inventory walk starts at the authenticated
bucket and key.

The export request retains the version 1 `known_base` hint and adds optional
`known_bases` for the dependency digests. Older peers can ignore the new fields.
Hints can become stale. The importer verifies
the resulting closure and target bytes before committing. A missing hinted key
or a rejected dependency leaves the CDC route available. This option is most
useful when reusing previously materialized authority across a slow link.

Import receives a four-byte big-endian header length, a JSON object descriptor
and the closure frame. It checks the signed whole-request SHA-256 as well as
the frame digest, proves each new authority record and verifies reconstructed
content against both the descriptor's chunk hashes and whole-object SHA-256.
For a new target, this proof streams the decoded windows once and checks the
chunk digests and ETag before publishing the authority record. The relay
buffers a definite small signed closure within 1 MiB and uses temporary
staging for larger or unknown lengths.
The destination publishes an ordinary S3 manifest through the existing
journal commit and enforces the same destination preconditions. A retry for
equivalent content and metadata returns the existing version, checked before
the manifest is written, with `"unchanged": true`.

## Declared sources

A producer that knows how its bytes come about can store the description instead of the bytes. Servers that
accept it advertise `"declared_source"`, the newest `source_version` they take (2).

```text
POST /_zeros3/v1/source
```

```json
{
  "source_version": 1,
  "bucket": "sim", "key": "run-17/x.npy",
  "object_sha256": "<SHA-256 of the producer's own output>",
  "content_type": "application/octet-stream", "metadata": {}, "expect_absent": true,
  "source": {"segments": [
    {"literal": "<base64: the file header>"},
    {"bytes": 8000000, "table": {"row": 8, "fields": [{"type": "<f8", "start": 0.0, "step": 0.001}]}},
    {"bytes": 4000000, "random": {"generator": "pcg64", "state": ["<state>"], "inc": "<inc>", "as": "<f4"}}
  ]}
}
```

The server generates the object, and publishes it only if its SHA-256 is `object_sha256`. The object has the ETag,
chunk list, preconditions, versions and range semantics of an ordinary PUT of the same bytes. With `"adopt": true` the
key already holds that object: only its stored form changes (no metadata or precondition fields then). The reply is
the commit response with `"stored": "source"`, or `"ordinary"` where the object's own compressed chunks cost no more.
A description that generates other bytes is refused with `409 SourceMismatch`, an invalid one with `400
InvalidSource`, an unknown field with `400`; nothing changes. At most two declarations generate at a time.

A segment is exactly one of:

- `literal`: at most 64 KiB in all.
- `table`: rows of `row` bytes (at most 4096) copied from `template` (base64, default zeros), with up to 16 `fields`. In
  row `i` a field at byte `at` holds `start + step * ((i / repeat) mod cycle)`; `repeat` defaults to 1, `cycle` 0 never
  wraps. `type` is a NumPy type string (`|u1`, `<i4`, `>f8`...). Integers wrap. In floating point the product and the
  sum are each rounded to the type; a 4-byte float with `"compute": "f8"` is computed in binary64 and rounded once.
- `random`: the output of a public generator from its complete `state`: `pcg64` and `pcg64dxsm` (NumPy), `gopcg` (Go
  `math/rand/v2`), `philox4x64` (`state` is the counter of the first block, plus `key`), `splitmix64`
  (`java.util.SplittableRandom`) and `mt19937` (624 words and `pos`; Python `random`, NumPy `RandomState`). `as` is `raw`
  (little-endian words), `<f8` (53-bit uniform, `low + scale*u`) or `<f4` (24-bit uniform). Distributions that reject
  samples (normals, bounded integers) have no fixed position per element and are not supported.

`skip` starts a segment that many bytes into its own output. Integers may be strings, decimal or `0x`. A recipe
holds at most 1024 segments and describes at most 5 GiB. It is stored readable: never describe secret data, and never
use a secret seed or key.

`zeros3 source put|adopt -recipe FILE (-file OUTPUT | -sha256 HEX) s3://BUCKET/KEY` sends a declaration.

### Edited sources

Bytes that began as a described stream and were edited since (gaps, corrections, inserted or deleted records, a measured
column in described rows) are declared with `"source_version": 2` and `"edit_bytes": N`: exactly N bytes follow the JSON in
the request body. They are a windowed delta (`ZW1` to `ZW4`, frames of at most 1 MiB, 64 MiB in all) whose base is the
source's whole output and whose target is the object. `source` then describes the unedited stream, `object_sha256` names
the edited object. The server proves both digests, the source's and the object's, before it publishes anything. It
searches for nothing itself.

The object is stored as a delta over the source, which is a record of its own that no object names: all edited versions
and keys share it, and it is collected with the last of them. The reply's `stored` is `edited`; `held` where that content
already had an optimized form, which stays; or `ordinary` where the edits cost about as much as the object's own chunks.

`zeros3 source put|adopt -from FILE -file EDITED s3://BUCKET/KEY` finds the edits on the producer's side and sends them;
a file without edits becomes a plain declaration.

Closure transfer (`replicate -authority-closure`) moves the recipe to peers that advertise the `source1` feature.
Chunk transfer, bundles and older peers receive the generated bytes.

## Peer repair

Repair reuses the v1 chunk fetch endpoint.

The local store determines which live logical digest is missing/corrupt and
requests exactly that digest from an explicit peer.

Candidate bytes are locally SHA-256 verified before CAS publication.

Repair changes physical content availability, not namespace roots.

`authority recover -from PEER -bucket BUCKET -key KEY` restores a native
closure for the SHA-256 named by the local live manifest. The peer must
advertise closure export and expose the same exact content at that key.
Recovery takes the exclusive maintenance lock, checks the depth constraints
of local dependents, and preserves readable authority records. Each
component is independently hashed before repair. Missing or unreadable
records are published bases-first after validation of the complete frame
and reconstruction of each record. A failed replacement keeps the existing
record until a fully written, fsynced replacement can be renamed over it.

### Authority diagnostics

`stats` reports store-wide live authority forms, recorded depth, direct
dependents, record file bytes and storage occupied by closure components.
The component amount includes the stored payload and per-record metadata
for packed copies, plus loose copies. These bytes are already in the chunk
store total. Comparing two stores after the same GC and repack policy gives
the measured savings for that workload.

`verify` and `doctor` report unavailable authority records and their issues.
`authority status` shows the static admission limits. Pass
`-bucket BUCKET -key KEY -probe-offset OFFSET` to measure logical CAS bytes
read by an individual 4 KiB authority range.

## Optional bulk transport v2

Bulk v2 is an optimization for moving the **same logical chunks** with far fewer
HTTP requests.

Discovery must advertise:

```json
{
  "bulk_protocol_version": 2,
  "max_bulk_chunks": 4096,
  "max_bulk_bytes": 67108864,
  "declared_source": 1
}
```

Current built-in client planning targets about 8 MiB logical payload per batch,
caps each batch at the advertised/server limits, caps concurrent bulk batches
at 4, and separately bounds in-flight frame memory.

These are implementation policies, not changes to logical object semantics.

### Endpoints

| Endpoint | Method | Body in | Body out |
|---|---|---|---|
| `/_zeros3/v2/negotiate` | POST | descriptor frame | missing-descriptor frame |
| `/_zeros3/v2/chunks/fetch` | POST | descriptor frame | data frame |
| `/_zeros3/v2/chunks/upload` | POST | data frame | JSON acknowledgement |

The three v2 endpoints require a signed payload: a fixed
`X-Amz-Content-Sha256` digest or signed aws-chunked chunks. `UNSIGNED-PAYLOAD`,
`STREAMING-UNSIGNED-PAYLOAD-TRAILER` and presigned requests are refused with
HTTP 403 `SignedPayloadRequired` before the frame is read. The built-in
clients always sign a fixed digest.

Clients bound every buffered native response they read: 64 MiB by default,
one chunk (`maxSyncChunkBytes`) for a v1 chunk GET, and four times the
snapshot payload limit for a snapshot listing with entries.

Objects still commit through:

```text
POST /_zeros3/v1/commit
```

There is no v2 object format.

## Bulk v2 frame format

All integers are big-endian.

Header:

| Offset | Size | Field |
|---:|---:|---|
| 0 | 4 | magic `ZS3B` |
| 4 | 1 | bulk protocol version = 2 |
| 5 | 1 | kind |
| 6 | 2 | reserved = 0 |
| 8 | 4 | record count |
| 12 | 8 | total logical record bytes |

Header length: 20 bytes.

Descriptor:

| Size | Field |
|---:|---|
| 32 | raw SHA-256 digest bytes |
| 4 | logical length |

Descriptor length: 36 bytes.

### Kinds

| Kind | Value | Records |
|---|---:|---|
| negotiate request | 1 | descriptors only |
| missing response | 2 | descriptors only |
| fetch request | 3 | descriptors only |
| data | 4 | descriptor followed immediately by `length` payload bytes |

For descriptor-only kinds:

```text
header
descriptor
descriptor
...
```

For data:

```text
header
descriptor + payload
descriptor + payload
...
```

The header `total` is the exact sum of all declared logical lengths, even for
descriptor-only messages.

### Bounds and validation

Current hard bounds:

```text
records per batch: <= 4096
logical payload:   <= 64 MiB
chunk length:      1..256 KiB
```

Parsers reject:

- bad magic/version/kind;
- nonzero reserved field;
- impossible totals;
- oversized count/bytes;
- invalid lengths;
- duplicate digests where duplicates are not allowed;
- one digest declared with conflicting lengths;
- truncated data;
- digest-mismatched payload;
- trailing bytes.

Negotiate requests may contain duplicate descriptors; the missing response is
de-duplicated.

Data frames are incrementally parsed and each chunk payload is SHA-256 verified
before publication.

## Bulk upload acknowledgement

Successful v2 upload returns JSON:

```json
{
  "chunks": 128,
  "bytes": 8388608
}
```

A later malformed record/checksum failure can leave earlier fully-published
chunks as unreachable/reusable CAS content, just like a failed streamed
PutObject. No object is visible until v1 commit succeeds.

## Snapshot endpoints

Snapshots are ZeroS3-native namespace roots, not S3 APIs.

Current v1 endpoints:

| Endpoint | Method | Purpose |
|---|---|---|
| `/_zeros3/v1/snapshot/create` | POST | capture current bucket/prefix root set |
| `/_zeros3/v1/snapshot/create-id` | POST | the same under the caller's `snapshot_id` |
| `/_zeros3/v1/snapshot/list` | GET | list snapshot summaries |
| `/_zeros3/v1/snapshot/show` | GET | inspect one snapshot |
| `/_zeros3/v1/snapshot/delete` | DELETE | remove one snapshot root |
| `/_zeros3/v1/snapshot/object` | GET | describe one snapshot-captured object for restore; the descriptor carries `object_sha256`; optional `session=` |
| `/_zeros3/v1/export` | GET | stream one snapshot, volume or file tree as a bundle or a tar |
| `/_zeros3/v1/snapshot/session` | POST, DELETE | open (`?id=`) or close (`?session=`) a restore session |

Snapshot IDs and keys travel in bounded JSON/query values rather than being
concatenated into filesystem paths.

### Creating a snapshot once

`create-id` (advertised as `"snapshot_create_id"`) takes
`{"snapshot_id": "<UUIDv7>", "bucket": B, "prefix": P}`. The snapshot is its own receipt:
while it exists, the same request returns it, whatever the bucket holds by then, and
another scope under its ID is refused with 409 `SnapshotScopeConflict`. An ID that names
no snapshot makes one only until 24 hours after its mint time; an older one, and any
with `"retry_only": true`, gets 409 `CommitOutcomeUnknown`, so a late retry does not
bring back a deleted snapshot. `zeros3 snapshot create` mints an ID when the server
supports it and settles a lost reply with `retry_only`; `-retry-id` takes the caller's.

### Exporting a snapshot, a volume or a file tree

`GET /_zeros3/v1/export?snapshot=<ID>&format=bundle|tar` (`"export"` in
discovery lists the kinds of roots). A bundle takes `base=<ID>`, `changes_only=1` and
`compression=off`, as `bundle export` does; a tar takes `prefix=`, `catalog=1`
and `portable=1`, as `snapshot export` does. `volume=<ID>` or `tree=<ID>` in
place of `snapshot=` takes `gen=<N>` (absent: the head) and, for a bundle,
`base=<N>`; a tree's tar takes `path=`. Only committed generations are exported:
edits a volume session has flushed but not published are not in them. The body
has no declared length.
An error found before the first byte is an ordinary error reply (409
`KeysAreNotFiles` when a key cannot be a file); a later one breaks the
connection, so a body that ends normally is complete. A bundle also ends with
its SHA-256, and a tar with `.zeros3/catalog.json`.

While a snapshot is exported, `DELETE /snapshot/delete` of it (or of the base)
answers 409 `SnapshotBusy`, and deleting an exported volume generation 409
`VolumeBusy`. The request does not hold up online maintenance.

### Restore sessions

`POST /_zeros3/v1/snapshot/session?id=<ID>` reads and validates the snapshot
once, as every describe otherwise does, and keeps a compact index of its
entries: the sorted keys with each entry's manifest UUID and SHA-256. It
returns `{"session": "<token>", "entries": N}`. A describe that adds
`session=<token>` binary-searches that index instead of reading the snapshot
again; the manifest itself is still read and checked against the recorded
SHA-256 each time. The format of the snapshot is unchanged.

The index is per session, never shared, and is dropped when the client closes
it (`DELETE ?session=`), after 15 minutes idle, when the snapshot is deleted,
or when the snapshot file's size or modification time no longer matches what
was read. A describe whose session is gone or unknown reads the snapshot in
full, so a lost session costs time and never changes an answer; a deleted
snapshot reports `NoSuchSnapshot` and a damaged one `SnapshotCorrupt`, as
before. The server keeps at most 4 sessions and at most 256 MiB of index;
past either it answers 503 and the client restores without a session. Servers
without the endpoint answer it with an error and are used the same way.

The built-in `snapshot restore` uses the same chunk negotiation/fetch/commit
primitives as replication.

Within one store, the payload is already present, so restore normally transfers
no new CAS payload.

Operational snapshot workflows are documented in
[OPERATIONS.md](./OPERATIONS.md).

## Volume endpoints

A server that advertises `volume_api` serves sparse volumes (see
[ARCHITECTURE.md](./ARCHITECTURE.md#online-volumes)) while it runs. All paths start with
`/_zeros3/v1/volume/`; requests are signed as usual. What the capability object does
not list is not supported: there is no multi-writer mode and no change notification. A server's operator can offer
volumes as NBD disks beside this API ([OPERATIONS.md](./OPERATIONS.md#volumes-as-disks-nbd)). An unknown query parameter or body field is refused with
`InvalidArgument`, never ignored.

| Request | Meaning |
|---|---|
| `GET list`, `GET show?volume=[&generation=]`, `GET generations?volume=` | committed state |
| `POST create` `{"size", "block", "fanout"}` | a new empty volume; only `size` is required |
| `POST open` `{"volume", "mode", "generation", "ttl_seconds", "handle", "take_over"}` | a handle, below |
| `GET status?handle=` | size, block, `sequence`, `durable_sequence`; keeps the handle |
| `GET read?offset=&length=` with `handle=`, or `volume=[&generation=]` | the raw bytes |
| `GET extents?offset=&length=` with the same | up to 1024 allocated ranges, and `next_offset` to go on from |
| `GET changes?volume=&from=[&from_volume=][&generation=][&offset=][&exact=1]` | up to 1024 ranges that `generation` (0: the head) maps otherwise than `from`, a generation of `from_volume` (default: the same volume; same geometry), and `next_offset` (0: no more). What is not named is equal; what is named may be. With `exact=1` the server reads these ranges and names only blocks whose bytes differ (holes and zeros are equal); a page then ends after 256 MiB read. `volume_api.changes_from_volume` announces both |
| `PUT write?handle=&offset=[&flush=1]` | the body, at the offset |
| `PUT write?handle=&vector=1[&flush=1]` | up to `max_write_parts` edits in one body, big-endian: u32 parts, per part u64 offset and u32 length, then their bytes. Each part is an edit of its own; the reply names the last |
| `POST clone?handle=` `{"volume", "generation", "parts": [{"from", "offset", "length"}]}` | maps ranges of a generation of any volume with the same block size, whole blocks only, without reading or storing content; durable when answered |
| `POST zero` or `POST discard` `?handle=&offset=&length=[&flush=1]` | reads as zeros; `discard` frees whole blocks |
| `POST resize?handle=&size=[&flush=1]` | what a shrink cuts off is gone; growing again reads zeros |
| `POST flush?handle=`, `POST publish?handle=`, `POST close?handle=` | below |
| `POST publish?handle=&note=1`, or with `volume=` | the body, a JSON object of at most `max_note_bytes`, becomes the generation's `note` and part of its commitment; always makes a generation. The next one does not inherit it |
| `POST publish?volume=` | publishes the state of whoever writes the volume; `NoSuchHandle` when nobody does |
| `POST fork` `{"volume", "generation"}` | a new volume that shares every block |
| `POST retain` `{"volume", "keep"}`, `DELETE delete?volume=[&generation=]` | old generations, or the volume |
| `POST export-object` `{"volume", "generation", "bucket", "key"}` | an ordinary object with the generation's bytes |

Offsets and lengths are bytes, of any alignment; whole blocks are cheapest. One read or
write carries at most `max_io_bytes`. A range that is not inside the volume is refused
whole with `InvalidRange` (416).

**Handles.** `open` with mode `write` gives the volume's only writer; a second one gets
`VolumeBusy`, or, with `take_over`, first closes the other as its owner would. With mode
`read` it pins one generation (0: the present head). `generation` for a writer is what
the head must be, or `VolumeConflict`. A handle ends after `ttl_seconds` (default 60)
without a request; any request that names it keeps it. A client may choose the handle, 32
random hex digits, so that an `open` whose reply was lost can be repeated.

**Edits.** Every edit reply has its `sequence` number: edits are numbered from the volume's
last one, in the order in which they took effect. An edit is applied whole. When its reply
arrives, every later read of the handle sees it; readers of generations do not.

**Flush.** `flush` returns `durable_sequence`: every edit up to it survives a crash of the
server. It covers all edits whose replies arrived before the flush was sent, on any
connection. After a crash the volume is in the state after some edit at or past the last
flush. `flush=1` on an edit flushes after it. An error `SessionFailed` means that the disk
refused a write or a sync: nothing more is accepted, the handle has to be closed and the
volume opened again.

**Publish and close.** `publish` commits the present state as a generation that stays until it
is deleted, and returns `generation`, `commitment` and `sequence`. `close` publishes too and
ends the handle; so does the end of its time, and a clean stop of the server. Generations
that appear in between are the server's own checkpoints: each is a state between two edits
and may become the head, but it is deleted when the next one exists, unless a reader's
handle holds it.

**After a lost handle** (`NoSuchHandle`: it expired, was taken over, or the server
restarted) a client opens again and looks at `last_session` and `last_sequence` in the
reply. If `last_session` is the `session` of the lost handle, or if `last_session`,
`last_sequence` and `generation` are all what the lost handle's own `open` had returned
(none of its edits became durable), nobody else wrote in between: the client sends its edits
after `last_sequence` again, in order, and has lost nothing. Otherwise somebody else wrote.

Errors: `NoSuchVolume`, `NoSuchHandle` (404), `VolumeBusy`, `VolumeConflict`,
`ReadOnlyHandle` (409), `InvalidRange` (416), `InvalidArgument` (400), `SessionFailed`,
`VolumeLogDamaged` (500), `TooManyHandles`, `SlowDown` (503), `InsufficientStorage` (507).

## Tree endpoints

A server that advertises `tree_api` takes changes of file trees (see [ARCHITECTURE.md](./ARCHITECTURE.md#file-trees)) while it runs.
All paths start with `/_zeros3/v1/tree/`; requests are signed as usual. An unknown parameter or field is refused, never ignored.

| Request | Meaning |
|---|---|
| `GET list`, `GET show?tree=[&generation=]`, `GET generations?tree=` | committed state |
| `GET stat?tree=[&generation=][&path=]` | one path: `inode`, `type`, `mode`, `links`, `uid`, `gid`, `size`, `mtime`, `target`, `device` |
| `GET ls?tree=[&generation=][&path=][&after=][&limit=]` | `entries` of a directory in the byte order of their names; with `more`, go on with `after` the last name and the `generation` of the answer |
| `POST apply?tree=[&create=1][&expect=[&commitment=]][&keep=][&deflate=1]` | the body, a batch, becomes one generation |
| `POST create`, `POST fork?tree=[&generation=]` | a new tree, empty or sharing everything with that generation |
| `GET diff?tree=[&generation=]&with=[&with_generation=][&common=1][&limit=]` | what differs between two generations of trees, by path with renames; with `common` what the second one did since the newest generation that both include (`tree_api` 2) |
| `POST merge?tree=` | brings a generation of a branch into the tree ([below](#merging-branches-of-a-tree); `tree_api` 2) |
| `POST retain?tree=&keep=`, `DELETE delete?tree=[&generation=]` | old generations, or the tree |

Content is read under S3 names ([below](#reading-a-generation-of-a-file-tree)).

**Batches.** The body is a sequence of JSON objects, at most 64 MiB as sent; with `deflate=1` it is a raw DEFLATE stream (RFC 1951).
The operations take effect in order, and all of them or none. Each names a `path` from the top of the tree; `..` is refused and symbolic links are not followed.

| `op` | Fields |
|---|---|
| `mkdir` | `mode`; with `all` missing parents too, and an existing directory is no error |
| `put` | the whole content of a file, made if missing: bytes at `offset`, then its `size` (without one: where the bytes end), then `mode`, `uid`, `gid`, `mtime`, each if given |
| `write`, `append` | bytes at `offset`, or at the end; `mode` only for a file that is made |
| `truncate` `size`, `punch` `offset` `length` | cut or lengthen; make a hole |
| `rename`, `link`, `clone` | `to`; as rename(2), link(2), and a copy that shares the chunks |
| `symlink` | `target` |
| `remove` | with `all` everything below, and a missing path is no error |
| `setattr` | `mode`, `uid`, `gid`, `mtime` |
| `mknod` | `type`: `fifo`, `socket`, `character device` or `block device`; `mode`; `device`, the number as stat(2) gives it |
| `setxattr`, `removexattr` | `name`, and the value as `text` or `data` |

`mode` is octal text. `mtime` is RFC 3339, or `@SECONDS.NANOSECONDS` with nine digits, which are added to the seconds also before 1970. Names that are not UTF-8 go as `path_base64`, `to_base64`,
`target_base64` and `name_base64` instead. Files a batch makes belong to the user the server runs as, unless `uid` and `gid` say otherwise.

**Content.** Bytes are `text`, `data` (base64) or `chunks`: a list of `{"sha256", "length"}` for a chunk the store has, of at most
`max_chunk_bytes`, and `{"length"}` for a hole. Cut by CDC v1 ([ARCHITECTURE.md](./ARCHITECTURE.md)), a file shares its chunks with equal objects;
`"open": true` marks a last chunk that no cut ended, which a later append may then join. What a file already has at the same place stays as it is.
Before anything changes the server looks for every chunk named. If it lacks some it answers `{"status": "missing", "missing": [{"sha256", "length"}...]}`,
at most 10 000 of them: send those (bulk upload or `PUT chunks`), then the same batch again. A chunk that nothing names yet can be collected in between, so a client must be ready to be asked twice.

**Answers.** `{"status": "committed", "root", "operations", "generations_deleted"}`, durable; `unchanged` if there was nothing to do. With `expect` the head must be
that generation, and that very one with `commitment`, or `VolumeConflict`; without it batches of several clients follow each other. `create=1` makes the batch
generation 1 of a new tree whose ID, a UUID, the client chooses. `keep=N` then deletes all but the newest N generations, except those in use.
An answer that is lost says nothing; a client that must know uses `expect` and looks at the head.

Errors: `NoSuchTree`, `NoSuchPath`, `NoSuchAttribute` (404), `VolumeConflict`, `VolumeBusy` (a mount or a long writer has the tree), `PathExists`,
`DirectoryNotEmpty` (409), `NotADirectory`, `IsADirectory`, `IsASymbolicLink`, `IsASpecialFile`, `InvalidArgument` (400), `SlowDown` (503), `InsufficientStorage` (507). The message names the operation by its number.
The API is not served below an owner's prefix.

### Merging branches of a tree

`POST merge?tree=` takes one JSON object of at most 1 MiB:

```json
{"from": {"id": "<UUID of the branch>", "generation": 5, "commitment": "<hex>"}, "expect": 12, "commitment": "<hex>",
 "base": {"id": "<UUID>", "generation": 9}, "prefer": "ours", "resolve": {"etc/app.conf": "theirs"}, "plan": true}
```

Only `from.id` is needed; its `generation` is the head otherwise. The base is found from what the roots say, or `base` names a generation that both sides include. The rules are in
[ARCHITECTURE.md](./ARCHITECTURE.md#file-trees). The answer has `status`:

- `unchanged`: the tree has all of it already. `fast-forward`: the tree has not changed since the base, and its next generation has the branch's content. `merged`: `changes` counts files and
  directories that were `added`, `removed`, `moved`, or got other `content` or `attributes`. All three have the head as `root`, but not with `plan`, which changes nothing.
- `conflicts`: **the status is 200 and nothing has changed.** Each of `conflicts` has the `path` that `resolve` can name, `kind` (`content`, `attributes`, `name`, `rename`, `deleted`, `directory`, `cycle`),
  and of `base`, `ours` and `theirs`, where it is there, `path`, `inode`, `type`, `size` and for content the ranges `changed`. At most 10 000 are listed, `more_conflicts` counts the others.
  `resolve` says for single ones, `prefer` for all others, whose changes count. A path in `resolve` that is not in conflict is refused.

`base`, `ours` and `theirs` of the answer are `UUID@GENERATION`. Errors besides those above: `NoCommonGeneration` (409): the message says whether there is none, whether it was deleted, or which generations to choose from.

In a transaction (below) a root of a tree can have `"merge": {}` beside `from`, with `base`, `prefer` and `resolve` if needed: the next generation is then the result of the merge. A conflict
that is left refuses the whole transaction with `MergeConflict` (409).

## Table endpoints

A table (`"tables": 1` in discovery) is a file tree whose files are immutable Parquet files and Iceberg metadata of format version 2. Its ID is the tree's, and its newest generation is
its state. Paths are below `/_zeros3/v1/table/`; they are served below an owner's prefix as well.

| request | answer |
|---|---|
| `GET list` | `tables`: ID, name, generation, metadata address, records, files, bytes |
| `GET show?table=&generation=` | the same with schema, partition fields, properties, branches and tags, snapshots |
| `GET metadata?table=&generation=` | Iceberg's metadata file as it is |
| `GET files?table=&generation=&snapshot=&ref=&as_of=&where=&stats=1` | the data files of one state with their `deletes`, and what the plan cost |
| `GET check?table=&generation=&deep=1` | problems, and files that nothing names; `deep` reads the footers |
| `POST fork?table=&generation=` | a table of its own with the same snapshots and files |
| `POST commit` | one change; the body is a `TableChange` |

```json
{"table": "<UUID>", "if": {"snapshot": 812, "schema": 0}, "operation_id": "load-2024-05-05", "ref": "main",
 "evolve": [{"op": "add", "path": "note", "type": "string"}, {"op": "rename", "path": "fare", "to": "price"}, {"op": "widen", "path": "id", "type": "long"}],
 "partition": [{"column": "at", "transform": "day"}, {"column": "id", "transform": "bucket[16]"}],
 "properties": {"zeros3.name": "sales.trips", "old": null},
 "remove_where": [{"column": "at", "op": ">=", "value": "2024-05-05T00:00:00Z"}, {"column": "at", "op": "<", "value": "2024-05-06T00:00:00Z"}],
 "add": [{"from": {"bucket": "in", "key": "a.parquet"}}, {"from": {"bucket": "in", "prefix": "day=5/"}}],
 "add_deletes": [{"from": {"bucket": "in", "key": "pos.parquet"}}, {"from": {"bucket": "in", "key": "eq.parquet"}, "equality": ["id"], "partition": {"at_day": "2024-05-05"}}],
 "refs": [{"name": "before-load", "type": "tag", "snapshot": 812}], "expire": {"keep": 5}, "keep_generations": 1}
```

- Everything is optional but `table`, or `create` with an ID that the client made or none. All of it is one generation, or nothing changes. Steps are taken in the order above; files make one snapshot.
- `add` takes whole files of any root (sources as in a composition), pinned to the version that was looked at. Its bytes stay as they are, and chunks are named, not copied.
  `path` chooses its place below `data/`; without it, it is made of partition, name and content, so that the same object twice is a conflict. `partition` states values
  (null for null); they must agree with the file, and one that the file does not prove needs `trust_partition`.
- `remove` names files by their paths, `remove_all` takes all of the branch. `remove_where` takes files whose every row matches all terms, and refuses the change if one matches in part.
  With `same_rows` the files that come must have as many rows as those that go; the snapshot is a `replace`.
- `add_deletes` adds delete files of format version 2 after the removals (DF242). Without `equality` a file has Iceberg's position deletes (`file_path`, `pos`, ordered), of data files of the branch or of `add`
  in one partition, none that `remove` takes. With `equality` its columns are those, matched to the table's, and `partition` (and `spec_id`) gives its partition, all of whose fields are needed. `path` as in `add`.
  The snapshot is an `overwrite`; the reply counts `delete_files_added`, `delete_files_removed` and `deletes_added`. Removing a data file removes the position delete files that name it alone.
- `merge_schema` adds columns that files have, and widens. A name that differs from another one only in case is refused: rename that one, or say what is meant by `evolve`. `allow_unmapped` leaves what the table has no column or type for in the file; the reply lists it in `unmapped_columns`.
- `create` takes `schema` (Iceberg's JSON) or the columns of the first file, all of which can then be null; or `import`: `{"metadata": "s3://B/K.metadata.json", "history": "all"|"current", "moved": {"hdfs://old/": "s3://B/"}}`.
- `refs` makes, moves (`snapshot`, or `from` another one; `fast_forward`, `if_snapshot`) and removes branches and tags. Moving `main` to an older snapshot is a rollback.
- `expire` forgets snapshots older than the newest `keep` of each branch (and `before`), or those in `snapshots`; what a branch or tag names stays. Files that no other snapshot has are removed.
- `if` has `snapshot` (of `ref`; 0: none), `generation`, `schema` and `spec`. An `operation_id` is kept in the snapshot that it made: a repeated request gets `"status": "repeated"` as long as that snapshot is there.
- A term has `op` `=`, `!=`, `<`, `<=`, `>`, `>=`, `in` (with `values`), `is_null` or `not_null`. Values are JSON numbers or strings as `files` prints them. No comparison holds for null or NaN.
- `files` returns files that may have matching rows. `snapshot`, `as_of` and tags have the columns of that time, branches those of now.

Errors: `TableConflict` (409): the state is another one than the change needs; look again. `InvalidArgument` (400), `NoSuchTable` (404), `DamagedTable` (500), and those of trees and compositions.

In a transaction a root of a tree can have `"table": {...}`, a `TableChange` without `table`, `operation_id`, `keep_generations` and `dry_run`; `expect` may be left out. The reply has `tables`, in the order of their IDs.

### Iceberg REST catalog

Below `/_zeros3/v1/iceberg` the server speaks a part of Iceberg's catalog protocol: `config`, namespaces of one level, and tables: list, load, create (also staged), commit and drop. The warehouse is a bucket
of the store. Writers get a location below `s3://BUCKET/_tables/` and put files there; a commit takes them into the table's tree and deletes them in the bucket.

- Tables are those with a name `NAMESPACE.TABLE` (property `zeros3.name`). A namespace needs no creation and has no properties. Dropping a table takes its name away; with `purgeRequested=true` it deletes the tree.
- All requirements of the protocol for format version 2 are checked, while no other change can get in. A commit that lost answers 409 `CommitFailedException`, and clients repeat it.
- A snapshot's files are found by comparing its manifests with those before. New ones must be Parquet below the writers' location; rows, sizes and partitions are compared with their footers.
  The table keeps its own manifests and the snapshot's number and summary.
- Delete manifests (merge-on-read) of format version 2 are taken like data: each position delete file must name data files of the branch, or of the same commit, in the partition its manifest gives;
  names below the writers' location are written anew in it. Each data file keeps the sequence number its writer gave. Snapshots that a commit expires keep their metadata until the next change.
- Refused: deletion vectors (version 3), statistics files, format versions other than 2, views, renames, namespaces of several levels (404 for a metadata table such as `t.files`), an owner's prefix.
- Requests are signed as all others, with the service name `s3`. Only here a body of at most 4 MiB may leave out `x-amz-content-sha256`, whose value is then computed from the body; it may also be the
  SHA-256 in base64, as Iceberg's Java signer sends it, and a path with `%` may be signed encoded twice.

## Array endpoints

An array collection (`"arrays": 1` in discovery) is a file tree whose files are a Zarr hierarchy, format 3 ([operations](./OPERATIONS.md#arrays)). Its ID is the tree's; readers of Zarr read generation N at
`s3://tree-ID-N/`. Paths are below `/_zeros3/v1/array/`; they are served below an owner's prefix as well. `path` is a node, `""` the root.

| request | answer |
|---|---|
| `GET show?tree=&generation=&path=` | the nodes: shape, data type, chunks, shards, codecs, files stored, and for nodes that are not understood `not_understood` |
| `GET read?tree=&generation=&path=&region=&npy=1` | the elements of `region` (`0:10,5:20:2,:,3`) in C order, little endian, or a .npy file; header `X-Zeros3-Array` says what was read |
| `GET diff?tree=&generation=&with=&with_generation=&path=` | arrays added, removed and changed; chunks whose elements differ and those whose bytes alone do |
| `GET check?tree=&generation=&path=&digest=1` | every stored chunk decoded; `elements_sha256` of all elements; problems by file |
| `POST write?tree=&path=&region=&expect=&keep=&npy=1&fill=1` | the body is the elements of `region` (no steps); one generation |
| `POST change` | one change; the body is an `ArrayChange` |
| `POST import?bucket=&prefix=&path=` | the objects below a prefix, a Zarr store, as a new tree; chunks are named, not copied |

```json
{"tree": "<UUID>", "create": false, "expect": 9, "keep_generations": 0, "path": "grp",
 "define": {"zarr_format": 3, "node_type": "group", "attributes": {}},
 "write": {"region": "0:2,300:340,700:740", "npy": false, "fill": false, "data": "<base64>"},
 "layout": {"shape": [24, 721, 1440], "chunks": [24, 256, 256], "inner_chunks": [24, 64, 64], "unshard": false, "codecs": [{"name": "bytes"}], "index_at_start": false},
 "pyramid": {"source": "0", "levels": 3, "factors": [1, 2, 2], "method": "mean", "full": false},
 "remove": false}
```

- One of `define`, `write`, `layout`, `pyramid` and `remove` per change. `create` makes a new tree (with `tree` an ID that the client made, or none). Every change is one generation or nothing;
  the reply has `generation`, `commitment`, `files_written`, `files_removed`, `chunks_encoded`, `chunks_kept`, `chunks_emptied`, `file_bytes`, `stored_bytes_new` and, for a pyramid, `levels` with the cells computed.
- `layout.shape` grows or shrinks an array: new elements are the fill value. `layout.codecs` are those of a chunk, or of an inner chunk when there are shards. `pyramid.factors` default to 2 on every axis
  but those named `t` and `c`; without `full` only cells that changed chunks of the source reach are computed, unless the source generation that the group names is gone.
- A write needs the array's data type and fill value to be understood; elements are sent as they are stored, little endian.

Errors: `NoSuchArray` (404), `ArrayNotUnderstood` (400): the node's codecs, type or grid are kept but not decoded, `DamagedArray` (500): a file does not decode or a shard's index is wrong, `InvalidArgument` (400), and those of trees.

## Composing an object

A server that advertises `"compose": 1` or more makes one object (from 3 on also a tree file, a directory or a part of a volume) out of ranges of what it already holds; no content passes
through the client. `POST /_zeros3/v1/compose`:

```json
{"compose_version": 1, "bucket": "b", "key": "shard.tar", "content_type": "application/x-tar",
 "sources": [
   {"bucket": "b", "key": "a.bin", "etag": "..."},
   {"bucket": "b", "key": "a.bin", "version": "<version ID>"},
   {"snapshot": "<ID>", "key": "a.bin"},
   {"volume": "<UUID>", "generation": 3, "commitment": "..."},
   {"tree": "<UUID>", "generation": 2, "path": "src/main.go"}],
 "ranges": [
   {"data": "<base64>"}, {"source": 0, "offset": 100, "length": 5000}, {"source": 4}, {"zeros": 512}],
 "size": 9000, "object_sha256": "..."}
```

- Without `ranges` every source is taken whole, in order. A range without `length` goes to the source's end. There is
  no least size. Limits: 64 MiB of request, 100,000 sources, 1,000,000 ranges, the largest object of a PUT.
- Each source is resolved once to an immutable version or generation (without one: the current version, the head), and
  cannot go away during the request. `etag` and `commitment` refuse any other: 412 `SourceChanged`. The reply's `sources`
  name what was read. Sources that name one tree or volume without a generation read the same one.
- `If-Match`, `If-None-Match: *` and `X-Zeros3-Operation-Id` are those of a PUT. A repeated operation answers
  without `sources` and `object_sha256`; another request body under its ID is another operation.
- `size` and `object_sha256`, when given, must be the result's: otherwise 409 `ResultMismatch`, and nothing is published.
- The object is what a PUT of the same bytes makes: MD5 ETag, SHA-256 and, without `cut_at_ranges`, chunks. It keeps no reference to its sources.
  `reused_bytes` counts what lies in chunks taken whole from a source; the rest is stored if it is new.
- `"cut_at_ranges": true` (needs `compose_version` 2 and a server that advertises 2) also ends chunks at both ends of every range of at least
  4 KiB, and inside a range where the source's own chunks end, once a chunk starts with one of them. A range that starts and ends at chunk
  ends of its source then stores nothing. The bytes, the ETag and the SHA-256 are the same; the chunks are no longer those of a PUT. Not for tar sources.
- `{"snapshot": ID, "prefix": P, "tar": true}` or `{"tree": UUID, "path": DIR, "tar": true}`, alone and without
  ranges, stores the tar stream that the export endpoint would send. A snapshot's holds its export time in the catalog.
- The server reads and hashes the whole result before it answers, about a second for each 600 MB. Whole-object copies
  are cheaper with `CopyObject`.

Other errors: 400 `MalformedRequest` (also for unknown fields), `InvalidArgument`, `EntityTooLarge`; 404 `NoSuchSource`,
`NoSuchVolume`, `NoSuchTree`, `NoSuchPath`, `NoSuchBucket`; 409 `KeysAreNotFiles`; 412 `PreconditionFailed`.

### Into a file tree or a volume

From version 3 on, `into` takes the place of `bucket` and `key`, and the result is one new generation of a tree or a volume:

```json
{"compose_version": 3, "into": {"tree": "<UUID>", "path": "etc/app.conf", "expect": 7, "mode": "0640"}, "sources": [...], "ranges": [...]}
{"compose_version": 3, "into": {"tree": "new"}, "sources": [{"snapshot": "<ID>", "prefix": "release/"}]}
{"compose_version": 3, "into": {"volume": "<UUID>", "offset": 1048576}, "sources": [{"bucket": "b", "key": "disk.raw"}]}
```

- **Sources and ranges** are those above, tar streams excepted. A source without a generation is the head before the request, also of the root that is written.
- **Tree.** The path's parent must exist. A file that is there gets the new content and keeps its other names; `"create": true` refuses it (409 `PathExists`). One whole source gives the file its attributes: a
  tree file all of them, an object the date of its version. `mode` (octal) and `mtime` (RFC 3339) go first.
- **Directories.** One source alone, without ranges, may stand for all below it: `{"bucket": B, "prefix": "p/"}` (at one instant), `{"snapshot": ID, "prefix": "p/"}`, or a tree and the `path` of a directory. Keys
  become paths as in `snapshot export`, or the request is refused with `KeysAreNotFiles`. It goes to a new path or an empty directory (409 `DirectoryNotEmpty`); `"replace": true` removes first what is there. A tree's directory comes with links, special files, attributes and extended attributes.
- **Volume.** The bytes go to `offset` on; a volume is not grown for them (416 `InvalidRange`). `"new"` makes one of just these bytes, with blocks of 4096.
- **By reference.** Chunks of which a range covers at least 16 KiB (tree) or whole blocks (volume) are named by the new generation, not read or stored: `reused_bytes`. The rest is read, verified and stored if it is
  new: `copied_bytes`. The new root depends on no source, only on chunks, which it keeps.
- `expect` refuses any other head: 409 `VolumeConflict`. A request with it cannot be applied twice, so it may be repeated after a lost reply. `X-Zeros3-Operation-Id`, `If-Match`, `If-None-Match`,
  `content_type`, `metadata` and `cut_at_ranges` are for objects and are refused.
- `size` and `object_sha256` are checked for files and volumes; the latter reads the result once.
- A tree or volume that a mount, an NBD client or a session has open for writing answers 409 `VolumeBusy`; the commits of other requests are waited for.

The reply has `tree` or `volume`, `generation`, `commitment`, `size`, `sources`, `reused_bytes`, `copied_bytes` and `stored`, what the commit wrote.

In a [batch of a tree](#tree-endpoints) the operation `compose` does the same for one path, with `from` (one source) or `ranges`, whose elements name their source themselves:
`{"op": "compose", "path": "a", "ranges": [{"from": {"bucket": "b", "key": "k"}, "offset": 10, "length": 5000}, {"data": "<base64>"}, {"zeros": 512}]}`. `write` (with `offset`) and `append` take `ranges` too.
`all` is `replace`, and `sha256` is checked.

### Patches

`"patch": 1` announces `GET /_zeros3/v1/patch?request=JSON`, with

```json
{"patch_version": 1, "from": {"volume": "<UUID>", "generation": 6}, "to": {"bucket": "b", "key": "disk.raw"}, "plain": false, "raw": false}
```

`from` and `to` are sources as above, whole; without `from` the patch is the whole content. The answer is a VCDIFF file (RFC 3284), complete before its first byte is sent. `X-Zeros3-Patch` is JSON: `size` and
`sha256` of the result, `patch_bytes`, `windows`, `literal_bytes`, `matched_bytes` (copied because the chunk lists say so), `read_bytes`, `hashed_bytes`, and what `from` and `to` were resolved to. `raw` is without compression, `plain` the RFC's format
and no more.

To apply one, a compose request of version 4 is followed by the patch: `X-Zeros3-Patch-Bytes` is the number of bytes after the JSON, `sources` holds the base or nothing, and there are no `ranges`. All else is as
for other compositions: `bucket` and `key`, or `into`; conditions, operation IDs (the patch is part of the operation), `expect`, `size`, `object_sha256`. The last defaults to what the patch says, as `content_type`,
`metadata`, `mode` and `mtime` do. A result must have a stated SHA-256, or each window its Adler-32, or the request is refused with 400.

- The base is the head of the volume or tree file in `into`: what stays in place is not written, and the volume takes the size of the result.
- 412 `SourceChanged`: the base has another size or, being an object, another SHA-256. 409 `ResultMismatch`: the bytes made are others; nothing is published. 400 `InvalidArgument`: a damaged patch, or one this server cannot
  read (windows over 64 MiB, `VCD_TARGET`, code tables, compressors other than `lzma`, more than `patch_max_bytes`). The patch is spooled as it arrives, so
  its length is bounded by the store's free space above the reserve, not by memory (DF240; 1 GiB before).
- The application header is JSON with `zeros3_patch` (1), `size`, `sha256`, `base` (`size`, `sha256`), `content_type`, `metadata`, `mode`, `mtime`, with `/` escaped. Other headers are ignored. Secondary compressor 2 is one xz stream for each
  kind of section, as xdelta3 writes it.

## Transactions

A server that advertises `"transaction": 1` or more changes many objects at once, all or none. `POST /_zeros3/v1/transaction`:

```json
{"transaction_version": 1,
 "if": [
   {"object": "s3://b/table/CURRENT", "etag": "..."},
   {"object": "s3://b/table/LOCK", "exists": false},
   {"empty": "s3://b/table/v8/"}],
 "do": [
   {"move_prefix": "s3://b/staging/42/", "to": "s3://b/table/v8/"},
   {"put": "s3://b/table/CURRENT", "text": "v8", "content_type": "text/plain", "metadata": {"by": "job 42"}},
   {"copy": "s3://b/a", "to": "s3://b/c"}, {"move": "s3://b/x", "to": "s3://b/y", "if_match": "..."},
   {"delete": "s3://b/old"}, {"copy_prefix": "s3://b/p/", "to": "s3://other/p/", "replace": true}, {"delete_prefix": "s3://b/tmp/"},
   {"restore_prefix": "s3://b/docs/", "snapshot": "UUID"}]}
```

- **Meaning.** Conditions and sources are read in the state before the transaction, and each key is written at most once, so the changes have no
  order: two objects can trade names, and a prefix can move below itself. A key that is both removed and written is written. A reader, a listing page,
  a snapshot or a restart after a crash finds the state before or after.
- **Copies and moves** take the version as it is, with ETag, metadata and `Last-Modified`; no content or manifest is read or written, whatever the size. (`CopyObject` makes a
  new version with a new date.) What a write replaces, and what a delete or move removes, stays as a retained version, as after the single requests.
- **Prefixes** are any beginning of a key; the rest of the name stays. A `*_prefix` source without objects is 404. Below the destination nothing may be left
  that the transaction does not take away itself: 412, unless `replace` is true, which removes all that is not written.
- **`restore_prefix`** makes what is below a prefix what a snapshot of the bucket has there: the same versions under the same names, nothing else. The snapshot must cover
  the prefix. The condition `{"prefix": "s3://b/docs/", "snapshot": "UUID"}` holds if every object below it is the snapshot's version and none is missing.
- **Conditions**: `etag`, `version_id` (as native object descriptors give it) and `exists` of an object; `empty` of a prefix. Copy, move and delete also take `if_match`.
  A condition that does not hold is 412 `PreconditionFailed` and names it. Deleting what is not there is no error.
- **Puts** carry `text` or `base64`, up to 1 MiB each and 8 MiB together. Put larger objects first, by any S3 client, under names that nobody reads, and move them.
- **Limits**: 1,000,000 changed keys (a move changes two), names of 1024 bytes, 64 MiB of request. While a transaction is planned and made durable other writes wait, readers do not:
  a little under a second for 100,000 moved objects.
- `X-Zeros3-Operation-Id` names the whole transaction ([receipts](#operation-receipts)): sent again, it gets the first reply and changes nothing. The same ID with
  another body is 400 `IdempotencyParameterMismatch`.
- `"dry_run": true` checks everything and counts, and changes nothing.

The reply: `{"transaction": "<UUID>", "written": 812, "removed": 811, "unchanged": 0, "bytes": 73400320, "objects": [{"object", "etag", "version_id", "size"}], "operation": "applied"}`.
`objects` lists the puts; a repeated request may leave it out where there are many. Without `transaction` nothing had to change. Other errors: 400 `InvalidArgument` (also for unknown fields),
404 `NoSuchKey`, `NoSuchBucket`; 403 `QuotaExceeded`, judged for the transaction as a whole.

In a bucket that keeps [S3 versions](../S3_COMPAT.md#object-versions) a transaction leaves what the single requests leave: what it replaces stays as the version it was,
each removal (a delete, the source of a move) leaves a delete marker, and an object copied, moved or restored into it is a version of its own with a new ID and date, as after
`CopyObject` (its content is shared). The reply counts the markers in `delete_markers`. Before DF228 such a bucket was refused.

This is no isolation between several requests of one client: read first, then state what was read as conditions. Bucket creation and multipart uploads take no part.

### Generations of trees and volumes in a transaction

With `"transaction": 2` a request of `transaction_version` 2 can also publish the next generation of up to 32 file trees and volumes, together with its changes of objects (`do` may then be left out):

```json
{"transaction_version": 2,
 "if": [{"tree": "<UUID>", "generation": 12}],
 "roots": [
   {"volume": "<UUID>", "expect": 7, "commitment": "<hex>", "from": {"id": "<UUID of a fork>", "generation": 3, "commitment": "<hex>"}, "note": {"build": 42}},
   {"tree": "<UUID>", "expect": 4, "do": [{"op": "put", "path": "contents.json", "text": "..."}]},
   {"volume": "<UUID>", "expect": 2, "size": 1073741824, "write": [{"offset": 4096, "ranges": [{"from": {"bucket": "b", "key": "k"}}, {"zeros": 512}]}]},
   {"tree": "<new UUID>", "create": true}],
 "do": [{"put": "s3://b/app/current.json", "text": "{\"volume_generation\": 8, \"tree_generation\": 5}"}]}
```

- **Preconditions.** Each participant names the generation it follows (`expect`, and if you like its `commitment`), or is new (`create`) under a UUID that the client made. If the head is another
  one the answer is 409 `VolumeConflict`, for trees as well, and nothing at all has changed. `if` can name heads that must not move but are not changed (412).
- **The new generation is always `expect` + 1**, also when its content is the same, so that an object of the same request can name it.
- **`from`** takes the whole content of a generation of another volume or tree (or an older one of the same), by reference: a few hundred bytes are written, whatever its size. This is the way
  to prepare: fork, change the fork by any API, check it, publish it in a transaction, delete the fork. A volume with another block size is refused.
- **`do`** has the operations of a batch of the tree API, **`write`** the ranges of a composition; `size` resizes a volume first, and a new one needs it.
  Sources are read in the state before the transaction. Chunks that a batch names must be there: else 409 `MissingChunk`.
- **What readers find.** All of it or nothing: a request that begins after another one saw any part of the transaction finds the rest. Two requests are still two looks: to see several roots at one
  instant take a capture, or read the pointer object and then the generations it names. These are immutable, and stay until somebody deletes them.
- **Volumes in a session, trees mounted for writing** take part (since DF228): the transaction holds the session or the mount while it runs, and edits and kernel requests wait (reads of a
  session go on). The new generation is every edit that returned before, flushed or not, with the transaction's own changes over it; `expect` is the head as always. The session and the mount
  go on from it, the kernel forgets what the operations changed, and a reopened session finds its edits counted. Refused: `from` over a session's edits that are not published (409
  `VolumeConflict`), `from` or `merge` into a mounted tree (409 `VolumeBusy`).
- **Others.** A participant has no other writer from the beginning of the request. Other volumes, trees and
  objects are written as before; only one short commit of the journal is shared. A single publication or deletion of a root that is named in `if` waits for that commit.
- **Receipts, dry runs, owners' addresses** work as above. The reply has `"roots": [{"tree" or "volume", "generation", "commitment"}]` in the order of the request.
- What a refused or interrupted request had stored is never shown, and is collected like that of any failed write.

## Stages

A server that advertises `"stage": 1` keeps changes that are prepared and not yet decided. The client chooses the ID, a UUID of version 8 that begins with `7a337374`. Every request can be repeated.

- `GET /_zeros3/v1/stage` lists stages; `?stage=ID` shows one; `?stage=ID&changes=1[&after=KEY]` lists what is staged, up to 10,000 rows and `next`.
- `POST /_zeros3/v1/stage` with `{"version": 1, "op": OP, "stage": ID, ...}`:

| `op` | fields | |
|---|---|---|
| `create` | `scopes` (`s3://BUCKET[/PREFIX]`, not overlapping), `ttl_seconds`, `note` | takes a snapshot of every scope, its base |
| `edit` | `keep`, `delete` (names), `delete_prefixes`, `from_snapshot` with `from_prefix`, `to`, `mirror`; `whole` (a scope) | rows only: `keep` stages names as the base has them, `from_snapshot` objects of a snapshot of this server. If it is not there yet, `"missing": true`: the stage then owns it; bring it (below) and repeat |
| `root` | `root`: `kind` (`tree`, `volume`), `target`, and `staged` if it exists | without `staged` a fork of the target's head |
| `check` | | `ready`, `prepared`, `plan`, or `refused` and `conflicts`; reads and hashes all staged content |
| `commit` | `prepared` | 412 for conflicts, 409 `StageConflict` for every other refusal; nothing changed then. Repeated: `"present": true` and the first result |
| `rebase`, `extend` (`ttl_seconds`), `discard` | | |

Payload is put as ordinary objects, by any request that writes one, at `BUCKET/KEY` in the bucket `stage-ID`; `.stage/` there is the server's. An empty object `.stage/gone/BUCKET/KEY` stages a
deletion. Snapshots are brought by [the requests for snapshots](#snapshots-between-servers-and-captures). After the commit the bucket answers writes with `503 SlowDown`.

`prepared` is the SHA-256 over, for each row in key order, the length of the key in the stage's bucket (8 bytes, little-endian), the key, and unless it is a deletion the SHA-256 of the manifest; then `SCOPE NUL BASE NUL WHOLE LF`
for each scope. With typed roots it is another digest over that one and one for each root. It names what would be decided, not what the result would be.

## Moving a volume or tree generation between servers

`"root_transfer": ["volume", "tree", "snapshot"]` lists the kinds of `/_zeros3/v1/root`; snapshots have a path of their own (below):

- `GET ?volume=<UUID>|tree=<UUID>&generation=<N>` (0 or absent: the head) returns the root file. With `hold=<token>`, a
  random name of the client's, the generation cannot be deleted for two minutes; repeating the request renews that, and
  `DELETE ?hold=<token>` ends it.
- `POST` with a root file as the body answers `{"status": "missing", "missing": [{"sha256", "length"}, ...]}` with up to
  about 65,536 chunks that the server lacks, or publishes the generation: `imported`, or `present` when it had it. The client
  sends the chunks (bulk transport, or a native stream) and repeats the same POST. Every answer goes one level deeper into the map,
  so what lies below a node that is still missing is not listed yet.
- An answer with `"next"` was cut. Repeating the POST with `from=<next>` goes on there instead of looking at everything again. That is
  only a matter of speed: the server publishes after a walk from the start, whatever `from` said.
- The server derives what a generation needs from the root alone, checks a tree as a whole, and publishes only what is
  complete. Chunks sent before that are garbage until then: maintenance may collect them, and the next answer names them again.
- `base=<N>&base_commitment=<hex>` must name the head when the server has the volume or tree already. `as=<UUID>` makes the content
  generation 1 of a new one. Conflicts are 409 `VolumeConflict`; an open writer is 409 `VolumeBusy`.

`zeros3 transfer` is this client. Objects and snapshots move with `replicate` and bundles.

## Build cache endpoint

Discovery announces `"gocache": 1`. `/_zeros3/v1/gocache` treats a file tree as a build cache in the go command's directory
layout. `tree` is its UUID, `job` a name of up to 64 letters, digits, `.`, `_`, `-` (default `default`).

- `POST ?create=1` makes an empty cache.
- `GET ?tree=&generation=&job=&hold=TOKEN` returns the index of a generation (0: the head), and keeps the generation for two minutes;
  `GET /_zeros3/v1/root?tree=&generation=&hold=TOKEN` renews that, `DELETE` with `hold` ends it.
- `POST ?tree=&job=&trim=SECONDS&keep=N` merges the actions one build used into the head. The answer is `missing` with the chunks
  (`missing`) and outputs (`unknown`) to send first, or `committed` or `unchanged` with the generation. A repeated commit changes nothing.

Index and commit are one message; integers are unsigned varints in their shortest form unless noted:

```text
"ZSBC0001" | generation | 32-byte commitment
outputs | per output: 32-byte SHA-256, how (1 byte), size, then
    how 0: the bytes (at most 4096)
    how 1: pieces | per piece: 32-byte chunk digest, length, chunk length, offset in the chunk
                    a zero digest is a hole and has the length only
    how 2: nothing: the receiver has it (commits)
actions | used | per action: 32-byte ID, number of its output, time of creation (signed varint, Unix nanoseconds)
32-byte SHA-256 of everything before
```

The first `used` actions of an index are those the job's last build used, in order; a commit lists all it used that way.
A commit's pieces are whole chunks. Chunks travel by the bulk protocol and the native stream.

**Compressed bulk fetch.** A bulk fetch of at most 512 chunks and 8 MiB with `X-Zeros3-Wire-Mbit: N` (1 to 199) may be answered with content type
`application/x-zeros3-native-stream`: the frame of the native stream, whose records are raw or DEFLATE. A server that does
not know the header answers with a plain frame.

## Action cache endpoint

Discovery announces `"actions": 1`. `/_zeros3/v1/actions` treats a file tree as an action cache: `ac/xx/KEY` holds an ActionResult (REAPI v2) as it was put,
`cas/xx/HASH` a blob, both named by lower-case hexadecimal SHA-256.

- `POST ?create=1` makes an empty cache.
- `GET ?tree=&generation=&hold=&action=KEY...&blob=HASH...` (at most 4096 of each) answers for actions and blobs of a generation (0: the head).
- `GET ?tree=&generation=&verify=1` reads every blob, compares it with its name and walks every result's closure (JSON).
- `POST ?tree=&trim=SECONDS&max=BYTES&keep=N` merges blobs, results and uses into the head. The answer (JSON) is `missing` with chunks to send, or
  `committed` or `unchanged`, with one entry per result: `added`, `same` (equal but for execution metadata, field 9), `kept` (another one stays) or
  `incomplete` with the blobs it lacks. A repeated commit changes nothing.

Both use one message; integers are unsigned varints:

```text
"ZSAC0001" | length | blobs: the message of the image endpoint ("ZSIM0001": generation, commitment, files under cas/ with their SHA-256)
actions | per action: 32-byte key, status (1 byte; answers: 0 absent, 1 offered, 2 present but not whole), length, the ActionResult
used | per action: 32-byte key (its age starts again; at most once a day)
32-byte SHA-256 of everything before
```

An answer offers a result only if every digest in it (output files, stdout, stderr, Tree or root Directory blobs and their files) is in the
generation in its size; it describes those blobs too. A Tree must hold every directory its directories name, and a root Directory digest given beside a
Tree must be that Tree's root. The empty blob is always there.

## Image endpoint

Discovery announces `"images": 2`, below an owner's prefix too. `/_zeros3/v1/images` reads and changes the file tree of a registry; it knows files and
digests, not images. The parameter `tree` is its UUID.

- `POST ?create=1` makes an empty tree.
- `GET ?tree=&generation=&hold=TOKEN&path=P&path=...` describes up to 1024 files of a generation (0: the head). With `head=N` it gives only the first N
  bytes of each. `hold` keeps the generation as for build caches.
- `POST ?tree=&keep=N` replaces, adds and removes files as one generation. The message names the generation it was made from. The answer is
  `missing` with the chunks to send first, `moved` if another generation is the head by now (nothing changed; read it and try again), or `committed`.
- Version 2 (DF220): `GET ?tree=&generation=&chunk=HEX&chunk=...` answers up to 1024 chunks (32 MiB) as files named by their digest, `how` 1 or 0;
  `POST ?tree=&lacks=1` with files of `how` 0, a digest and a length answers with those that are lacking; `POST ?tree=&upload=1` with files of `how` 1
  stores those chunks (each compared with its digest).

Below an owner's prefix (`/_zeros3/owner/NAME/_zeros3/v1/images`) the tree must be the owner's, and `create=1` makes it so. There a chunk is present
only if the owner has had it: in the tree when the server first looked, sent with `upload`, or named by its commits since. `lacks`, `chunk` and a
commit's `missing` answer by that, never by what the store holds for others. A hold below the prefix ends by its time.

Both use one message; integers are unsigned varints in their shortest form unless noted, strings and bytes follow their length:

```text
"ZSIM0001" | generation | 32-byte commitment
paths to remove | per path: string
files | per file: path, how (1 byte), 32-byte SHA-256 (commits; zero in answers), size, then
    how 0: nothing: there is no such file (answers)
    how 1: the bytes (at most 8 MiB in a commit)
    how 2: chunks | per chunk: 32-byte digest, length
           pieces | per piece: number of its chunk plus one, length, and the offset in the chunk as a signed varint
                    relative to where the last piece of that chunk ended; number 0 is a hole and has the length only
    how 3: the first bytes (answers with head)
32-byte SHA-256 of everything before
```

The server compares the content of every file with its SHA-256, and with the digest in its name for `blobs/sha256/HEX` and `zeros3/layers/HEX.tar`.
Files up to 1 MiB are answered with their bytes. Chunks travel by the bulk protocol and the native stream.

A recipe, `zeros3/replay/HEX`, is

```text
"ZSGZ0001" | 32-byte SHA-256 of the layer | its size | size of the blob | members
per gzip member: bytes of the layer in it, header, 8 bytes of trailer, skeleton, units | per unit: its bytes
```

with skeleton and units as in the store's gzip recipes. It is a claim: whoever rebuilds a blob compares its digest.

## Snapshots between servers, and captures

Snapshots go under their own ID, through `/_zeros3/v1/root/snapshot`:

```text
GET  ?snapshot=ID[&hold=TOKEN]   the descriptor, as in a bundle; hold as for other roots
POST ?manifests=ID               body [[first, count], ...]: these manifests, by their place in UUID order, as many as fit in 8 MiB
POST ?import=manifests           body: manifests. {"status": "stored"}, or "missing" with the chunks to send first
POST ?import=snapshot            body: the descriptor. "imported", "present", or "manifests" with the runs that are missing
```

`"catalog"` in `root_transfer` announces snapshots as catalogs (ARCHITECTURE, "Scope catalogs"):

```text
GET  ?snapshot=ID&form=catalog   the root if the snapshot is a catalog, magic ZSCR; else the descriptor
GET  ?snapshot=ID&form=root      the same; else an empty body
POST ?import=catalog             body: the root. "imported", "present"; "missing" with map nodes to send as chunks, one level of the map after the other;
                                 "manifests" with "refs" (base64 of UUID, 16 bytes, and SHA-256, 32, of each); or "frame": send the descriptor
POST ?refs=ID                    body: such a list, not encoded. These manifests, as many as fit in 8 MiB, in the order asked for
```

The destination checks the nodes and that every row it did not have agrees with its manifest, then publishes the same root. In the answers of
`snapshot/create`, `list` and `show`, a catalog has `commitment`, the root's SHA-256, and `content`, the digest of its map.

A manifest travels as UUID (36 bytes), SHA-256 (32), length (4, big-endian) and the bytes a bundle has for it. The destination stores none
before its content, and publishes the descriptor when every manifest and its content is there and agrees with it.
What nothing names yet may be collected; the next answer asks for it again.

`"capture": 5` announces `/_zeros3/v1/capture`; 1 has no `with`, `of`, `revert` and `DELETE`, 2 no `fork`, `apply`, `workspace` and `with=base`, 3 no `experiment`, 4 no `beside`. `POST` takes a capture:

```json
{"version": 1, "series": "UUID", "new": true, "operation": "UUID", "name": "shop", "declared": "paused",
 "members": [{"name": "docs", "kind": "snapshot", "bucket": "shop", "prefix": "docs", "expect": "SUMS"}, {"name": "db", "kind": "volume", "id": "UUID"}]}
```

The client chooses both UUIDs; an operation that was done answers with its capture and `present`. Without `new` the series exists, and without
`members` they are those of its last capture. The answer is the record, which is also the file `capture.json` of the series' generation:
each member with `id`, `generation`, `commitment` (of a snapshot the SHA-256 of its descriptor), `made`, and `expected` if it has a list. `GET ?series=UUID[&generation=N][&check=1]`
returns a record, with `check` and `missing` members; `GET` alone the last of each series; `POST ?series=UUID&prune=N` removes all but N,
`DELETE ?series=UUID` the whole series. A member `{"kind": "records", "id": "UUID"}` (DF239) is a record collection: its head at the instant, with
`files` its records and `bytes` those of its keys and values; a capture keeps it from retention, `check` and restore take it, and comparisons,
`revert`, `fork`, `beside`, `apply`, `of` and transfers refuse a series with one (400 `InvalidArgument`, naming the member).

- `GET ?series=UUID&generation=N&with=[SERIES@]M&limit=100` compares two captures, `with=now` one with the present state: `{"from", "to", "equal", "needs_bytes", "members": [{"name",
  "kind", "status": "equal|changed|added|removed|replaced", "added", "removed", "changed", "renamed", "bytes", "to_bytes", "differing_bytes", "changes": [{"path", "change", "was", "size", "old_size"}], "ranges": [{"offset", "length"}], "more"}]}`.
- `POST` with `"series"`, `"operation"` and `"revert": {"generation": N, "commitment": "HEX", "expect": M, "dry_run": false}` makes the members what capture N has, by one transaction, and answers
  `{"capture": RECORD, "restores": "SERIES@N", "before": "SERIES@M", "transaction", "written", "removed", "generations"}`. Without `expect` the server takes capture M itself if the newest is not the present state.
  409 `VolumeConflict` or 412: the members are not as in M. 409 `VolumeBusy`: one is in use. A repeated operation answers with its capture. `dry_run` answers with `changes`, a comparison as below, and `refused`.
- `POST` with `"new": true`, a name and `"of": "SERIES@N"` instead of members makes a series whose first capture has the members and the instant of that one.
- `"experiment": {"roles": [{"member": "ckpt", "role": "checkpoint|corpus|array|data", "order": "PATH", "seed": N}], "parent": "SERIES@N"}` beside a capture makes it a capsule (OPERATIONS, "Experiments"): the series' generation
  also holds `experiment.json` (`format` "zeros3-experiment", version 1: `parts` with `physical` and `logical` digests and what each role found) and `experiment/MEMBER.files` and `MEMBER.samples`, all read with the series' S3 names
  (`tree-SERIES-N`). Without `roles` they are the newest capsule's. 409 `VolumeBusy` from a deletion of a generation or tree names the capsule that keeps it.
- `POST` with `"new": true` and `"fork": {"of": "SERIES[@N]", "only": ["conf"]}` makes a workspace: the members are new trees and volumes from those of the capture, and objects in the bucket `work-SERIES` below `MEMBER/`. The record
  has `"fork": {"of", "commitment", "members"}`, and every later capture of the series keeps it. `DELETE ?series=UUID&workspace=1` removes it with its trees, volumes and bucket.
- `POST` with `"apply": {"of": "SERIES[@N]", "expect": M, "take": {"docs": "ours|theirs"}, "dry_run": false}` brings what that series has since the newest common state into `"series"`, by one transaction, and answers
  `{"capture": RECORD, "applied": "SERIES@N", "base": "SERIES@K", "before": "SERIES@M", "written", "removed", "members": [{"name", "kind", "status": "kept|taken|merged|conflict", "taken", "own", "conflicts": [{"path", "kind",
  "ours", "theirs"}], "more"}], "conflicts": 0, "refused"}`. The record has `applied`, as `fork`. With conflicts the answer is 200 with `refused`, and nothing has changed. Without a `capture` nothing had to. 409 `VolumeConflict`: no common state, or
  the members changed meanwhile.
- `POST` with `"new": true`, `"members"` and `"beside": {"of": "SERIES@N"}` (DF239) makes a series beside a workspace from what another copy of it made after capture N: its trees and volumes as they are (the client brought
  them under new IDs), its snapshots' objects in `work-SERIES` below `MEMBER/`. Every member must be one of capture N's. The record has `"fork": {"of", "commitment", "members", "copy": true}`; `apply` of the series into
  the workspace then has capture N as its base, and merges trees against their generation there: files that both copies made since, with the same numbers, are two files.
- `GET ?series=UUID&generation=N&with=base` compares a workspace (N = 0: as it is now) with the newest state that came from what it was forked from.
- `GET /_zeros3/v1/export?format=changes&changes=SERIES&generation=N[&since=K|&full=1][&compression=lzma|gzip|off]` streams a file of changes: the container of an archive with the feature `changes` (its README.txt has the format).
  A client imports it with the requests for roots, snapshots and chunks.

## Derivations

`"derive": 1` announces `/_zeros3/v1/derive` ([operations](./OPERATIONS.md#derivations-archives-unpacked-once-and-kept-up)).

```json
{"version": 1, "new": true, "series": "<UUID>", "operation": "<UUID>", "name": "botocore", "keep": 10, "plan": false,
 "recipe": {"version": 1, "inputs": [{"name": "rel", "bucket": "pypi", "prefix": "botocore"}, {"name": "src", "tree": "<UUID>", "generation": 0, "path": "dist"}],
            "steps": [{"input": "rel", "op": "unpack", "include": ["*.whl"], "exclude": [], "to": "unpacked", "strip": 0}]}}
```

`POST` runs it. Without `new` the series exists and its recorded recipe is used unless `recipe` is given; without `series` a new derivation is named by its operation. A repeated operation answers with
the record it made and `present`, as does a run whose recipe and inputs are those of the last complete record. The answer is the record, `derive.json` in the series' generation beside `capture.json`
and `derive-units.jsonl`: `recipe`, `recipe_id` (SHA-256 of the canonical recipe), `operators` with versions, `inputs` (`kind` tree or snapshot, `id`, `generation`, `commitment`, of a snapshot `content`),
`inputs_id`, `output` (`tree`, `generation`, `commitment`, counts), `complete`, `units`, `units_sha256` and `work` (`kept`, `moved`, `made`, `removed`, `members_reused`, bytes `named`, `decoded`, `written`,
`read`). `plan` says what a run would do and writes nothing. 409 `DeriveConflict` or `DeriveRefused` lists what kept the run from publishing anything, 409 `VolumeBusy` a writer of the output or the series that
is open. `GET ?series=UUID[&generation=N]` returns a record, with `verify=1` the check: `{"ok", "entries", "bytes", "bytes_decoded", "differences", "missing"}`. Pruning is that of captures
(`POST /_zeros3/v1/capture?series=UUID&prune=N`). Below an owner's prefix as well (DF239).

## Views

`"views": 2` announces read sessions over several roots, 1 those without `select` ([operations](./OPERATIONS.md#views-reading-one-state-while-everything-goes-on)).

```json
{"version": 1, "view": "UUID", "ttl_seconds": 600, "members": [
  {"name": "docs", "kind": "snapshot", "bucket": "shop", "prefix": "docs"}, {"name": "db", "kind": "volume", "id": "UUID"},
  {"name": "conf", "kind": "tree", "id": "UUID", "generation": 7, "commitment": "HEX"}, {"name": "old", "kind": "snapshot", "id": "UUID"}]}
```

- `POST /_zeros3/v1/view` opens one. The client chooses its UUID; the same request again answers with the same view and `present`, another request under the UUID is 409 `VolumeConflict`.
  Instead of `members`, `capture` (with `generation`, or the newest) or `from`, an open view, says what to show. `max_age_seconds` allows the cut of an open view of the same members (`shared`). `cut`
  refuses any other cut, and `commitment` any other member, with 409. The answer is the record: `bucket`, `cut`, `at`, `expires`, and the members with `id`, `generation`, `commitment` and `path`.
- `GET ?view=ID` returns the record and renews the view, durably; `GET` alone lists the views; `DELETE ?view=ID` ends one. Requests that are reading it finish.
- **Files.** To `ListObjectsV2`, `HeadBucket`, `GetBucketLocation`, `HeadObject` and `GetObject` the view is the bucket `view-UUID`, as generations of trees are buckets (below). Objects have their
  ETags, content types and metadata; ETags of others name a file in its generation. `X-Zeros3-View-Cut` in an answer is the cut. A real bucket of that name goes first.
- `POST /_zeros3/v1/view/read?view=ID` with `{"reads": [{"path": "docs/a", "offset": 0, "length": 100}, ...]}` reads up to 4096 ranges and 64 MiB. The answer is the length of a head (4 bytes, big-endian), the
  head, JSON with `cut` and one of `results` per range, and the bytes of all ranges in order. A result has `size` and `etag` of the file and the `length` that follows, which is shorter where the file
  ends, or `error` `NoSuchKey`. An answer shorter than its `Content-Length` was cut off.
- `GET /_zeros3/v1/view/extents?view=ID&path=P[&offset=N]` returns `size` and up to 4096 `extents`, `[offset, length]`, of a volume or sparse file; the rest reads as zeros. `next` is where to go on.
- **Selections** (views 2). `"select": {"MEMBER": {"columns": ["a"], "where": "a > 5", "statistics": false}}` in the request has a member show its Parquet files by columns and row groups
  ([operations](./OPERATIONS.md#selections-only-the-row-groups-that-matter) has the conditions). The member's record repeats it as `select`, and `selected` counts files, row groups, rows and bytes, before and after; `digest` is of the
  names, sizes and ETags that are shown; for a table it counts `rows_deleted`, `row_groups_deleted` and `row_groups_rewritten` too. The cut depends on `select`. With `from` or `capture` members are named as they are there; one that has a selection takes no other. The ETag of a file is of its content's description, `HEX-1`;
  one whose columns and row groups are all kept is the source with its ETag.
- `GET /_zeros3/v1/view/plan?view=ID&member=NAME[&after=PATH]` returns up to 1000 `files` in order of path, and `next`: `path`, `size` and `etag` of the source, `state` (`rows`; `empty`: its schema only; `omitted`; `unread`: Parquet that is
  shown whole; `other`), `row_groups` of the source, `keep`, their numbers from 0, `rows`, `rows_kept`, `shown_size` and `shown_etag`. A reader that can take row groups by number needs nothing else from the view.
- 404 `NoSuchView`: it ended or never was. 503 `TooManyHandles`: the store, or the owner, has too many. Below an owner's address a view takes that owner's roots only, and other owners' views do not exist.

The server proves what it reads against its chunks. A client that wants its own proof has generations and commitments in the record and reads trees and volumes as `transfer` does; the view keeps them meanwhile.

## Versions of datasets

`"dataset": 1` announces `/_zeros3/v1/dataset` ([operations](./OPERATIONS.md#versions-of-a-dataset-changes-and-iceberg-tables)). A version is a capture; its files are the objects of one snapshot member.

`GET ?series=UUID&since=[SERIES@]M|none[&generation=N][&member=NAME][&where=COND]...[&commitment=HEX]` answers with `application/x-ndjson`, lines of JSON that lead from capture M to capture N (the newest):

```json
{"format": "zeros3-dataset-changes", "version": 1, "name": "events", "member": "data", "bucket": "lake", "prefix": "events/", "from": {"capture": "UUID@M", "commitment": "HEX", "created": "...", "files": 10, "bytes": 60087},
 "to": {...}, "where": ["region=eu"], "schemas": [{"id": "1200707f0b559abd", "columns": [{"name": "id", "type": "long"}, {"name": "tags", "type": "list<string>"}]}]}
{"change": "replaced", "path": "dt=2026-01-01/a.parquet", "size": 6341, "sha256": "HEX", "etag": "...", "partition": {"dt": "2026-01-01"}, "records": 40, "schema": "1200707f0b559abd", "was": {"path", "size", "sha256", ...}}
{"end": true, "lines": 1, "added": {"files": 1, "bytes": 6341, "records": 40}, "removed": {...}, "renamed": {...}, "unchanged": 9}
```

- `change` is `added`, `removed`, `replaced` (other bytes under one path) or `renamed` (the bytes of a file that went). A replaced file counts under `added` and `removed`. An object that was stored again with the same bytes is
  unchanged. Lines are in the order of paths. The same request for the same two captures has the same answer, byte for byte.
- **Only a feed with its `end` line, and as many lines as it says, is complete.** An error after the first byte breaks the connection.
- `partition` has the directories `NAME=VALUE` of the path, percent-decoded; `__HIVE_DEFAULT_PARTITION__` is null. `records` and `schema` are those of files called `.parquet`, `.parq` or `.pq`, from their footers; `problem` says why one has none.
  A schema's `id` is a digest of names, types and what may be null, so it is the same in every feed. Types have Iceberg's names; others, as `uint64` or `timestamp_ns`, are types that Iceberg's format 2 lacks.
- `where` is `COLUMN=V[,V...]`, or `<`, `<=`, `>`, `>=` with one value, compared as strings; all must hold. Both versions are selected before they are compared, so a file that left the selection is `removed`. Null matches nothing.
- 410 `VersionExpired`: one of the captures was pruned or never made, or its snapshot is gone. 409 `VolumeConflict`: the base has another commitment than `commitment`.

`POST` publishes versions as snapshots of an Iceberg table (format version 2):

```json
{"version": 1, "series": "UUID", "generation": 7, "member": "data", "to": "s3://tables/events", "partition": "dt:date,shard:int", "only": false, "keep": 30, "dry_run": false}
```

All captures after the last one that the table has, up to `generation` (the newest), get a snapshot each, in one transaction; with `only` just the last of them. The answer has `location`, `metadata` (the metadata file, for a catalog or engine), `etag` (of `metadata/version-hint.text`), `table_uuid`,
`version`, `capture`, `snapshot_id`, `published` (by capture: `snapshot_id`, `operation`, `added`, `removed`, `ignored`, `schema_id`), `files` (of the current snapshot), `expired_snapshots`, `written_objects`, `removed_objects`, `metadata_bytes`. Snapshot IDs are strings here,
as they do not fit into a double. The request may be repeated: a table takes each capture once. `keep` removes all but so many snapshots and the files that only they had. `partition` is for a new table only.
409 `VolumeConflict`: another publication came first, the table is another series', or another program changed it. 400: what no table can say, with the file and the column. Neither request is served below an owner's address.

## Training corpora

`"corpus": 1` announces `/_zeros3/v1/corpus` ([operations](./OPERATIONS.md#training-corpora-samples-orders-and-lineage); section 16zj5). A corpus is a file tree; each generation of it has `corpus.json` (the head), `pages/SHA-256.jsonl` and
`data/...`, the items by reference. Not served below an owner's address.

`POST` builds the next generation:

```json
{"version": 1, "tree": "UUID", "create": true, "expect": 0, "samples": "auto", "split": {"by": "hash", "seed": "s1", "parts": [{"name": "train", "weight": 98}, {"name": "val", "weight": 2}]},
 "sources": [{"name": "", "capture": "SERIES@7", "member": ""}, {"name": "own", "tree": "UUID", "gen": 4, "prefix": "shards"}, {"snapshot": "UUID", "prefix": "x"}, {"corpus": "UUID", "gen": 2, "splits": ["train"]}],
 "parents": [{"tree": "UUID", "generation": 2}], "derivation": {"filter": "dedup-v3"}, "fresh": false, "dry_run": false}
```

The answer has `status` (`committed`, or `planned` for `dry_run`), `generation`, `commitment`, `root`, `samples`, `items`, `base`, `compared` (`catalog`, `snapshot`, `tree`, `versions` or `none`: how the base's sources
were compared), `items_indexed`, `bytes_indexed`, `items_removed`, `items_moved`, `pages_read`, `pages_written`, `pages_kept`, `samples_added`, `samples_removed`, `pages`, `index_bytes`. Without `fresh`, the newest generation is the base and
only pages that a change falls in are read; the root does not depend on it. `split` is for a new corpus; a split by `dir` takes the first directory below a source. 409 `VolumeConflict`: `expect` is not the newest
generation, or another build came first. 410 `VersionExpired`: a capture was pruned.

`GET ?tree=UUID[&generation=G][&commitment=HEX][&split=S][&shuffle=none|global|window&seed=S&epoch=E[&window=PAGES]][&rank=R&world=W][&from=N][&count=N][&format=tar|index][&meta=1]` streams the
plan's samples: a tar in WebDataset's form (`KEY.PART` members; a key that occurs twice gets `~POSITION`; `meta` adds `KEY.zeros3.json` with ID, position and key), or with `format=index` lines of
JSON: a head `{"corpus", "generation", "commitment", "root", "plan", "from"}`, then per sample `{"position", "id", "key", "parts": [{"name", "path", "offset", "length"}]}`, where `path` is the tree's S3 name `data/...`.
Positions count the rank's share. Every sample's bytes are checked against its ID before they are sent; a stream that breaks off is cut, not ended. Query parameters `X-Amz-*` of a presigned URL are ignored here.

- `GET /show?tree=UUID[&generation=G][&splits=1]`: `head` as stored, and with `splits` the samples of each split.
- `GET /verify?tree=UUID[&generation=G]`: `ok`, `root`, `samples`, `items`, `bytes_read` and up to 100 `problems`, from the generation's own bytes.
- `GET /diff?tree=UUID&generation=G&with=UUID&with_generation=H[&limit=N]`: `added`, `removed`, `same`, `pages_read` and up to `limit` (1000) `samples` with `change`, `id`, `key`. Pages that both share are not read.
- `GET /sample?tree=UUID[&generation=G]&id=HEX` or `&position=N` with a plan: `sample` (as an index line), `page`, `line`, and with `proof=1` `head` and `page_text`, from which the root and the sample's place follow;
  with `data=1` the sample as a tar.

The root is the SHA-256 of `"zeros3-corpus 1\n"`, `"split "` and the split as JSON without HTML escapes, `"\n"`, then for each page `"page " SHA-256 " " samples "\n"`. A sample's ID is the SHA-256 of `"zeros3-sample 1\n"` and, for each part
in byte order of names, `name "\n" length "\n" bytes`. The global order sorts by the first 8 bytes, big-endian, of SHA-256(`"zeros3-order 1\0" seed "\0" epoch "\0" ID-hex`), ties by canonical place; `window` sorts pages
by the same key of `"page\0"` and their first ID, and samples within each run of `window` pages. A split by hash puts a sample at SHA-256(`"zeros3-split\0" seed "\0" ID-hex`) modulo the sum of weights.

## Package sets

`"packages": 1` announces `/_zeros3/v1/packages` ([operations](./OPERATIONS.md#package-sets-go-modules-and-python-packages-for-builds-without-the-internet); section 16zj7). A set is a file tree; each generation has
`packages.json` (the head), `go/ESCAPED-MODULE/@v/ESCAPED-VERSION.mod|.zip|.info` and `@v/list` (Go's module proxy protocol, escaped as the go command escapes), `pypi/files/NAME` and `NAME.metadata` (PEP 658),
`pypi/simple/[PROJECT/]index.html` (PEP 503, repository version 1.1), `zeros3/locks/NAME` and `zeros3/statement.json`. Not served below an owner's address.

`POST` builds the next generation:

```json
{"packages_version": 1, "tree": "UUID", "create": false, "expect": 0, "fresh": false, "sources": [{"tree": "UUID", "generation": 3, "prefix": "cache/download"}],
 "locks": [{"name": "app.sum", "ecosystem": "go", "data": "BASE64"}], "unlock": ["old.sum"], "remove": ["go:example.com/a@v1.0.0", "pypi:numpy@2.2.0"],
 "only_locked": true, "prune": false, "parents": [{"tree": "UUID", "generation": 2}], "derivation": {"by": "ci"}, "plan": false}
```

A source is a tree (or a host directory, only for a build in the process that opened the store). The answer has `status` (`committed`, `unchanged`, `planned`, `incomplete` with `plan`), `generation`, `base`, `commitment`, `root`,
`members`, `files`, `bytes`, `locks`, `members_added`, `members_extended`, `members_removed`, `files_same`, `files_same_unread` (known equal by their extents), `files_read`, `bytes_read`, `files_taken`, `bytes_taken`,
`files_skipped`, `files_ignored`, `bytes_written`, `missing`, `conditional`. 409 `PackageSetConflict`: a version with other bytes, a lock whose hash a file does not have, a closure that is not complete (nothing is committed);
409 `VolumeConflict`: `expect` is not the head, or another build came first.

- `GET /show?tree=UUID[&generation=G][&members=1]`, `GET /verify?...` (`ok`, `root`, `bad`: every file, METADATA, page, lock and the statement against the head), `GET /diff?tree=&generation=&with=&with_generation=`
  (`added`, `removed`, `changed`, `locks_added|removed|changed`, `bytes_added`).
- `GET /export?tree=UUID[&generation=G][&lock=NAME]`: a tar, `packages.json` first, then every file by path. With `lock` it is that lock's closure (its files, their versions' `.info` and their wheels' metadata) as a set
  of its own: one lock, the generation as parent with `relation` `selected`, its own root. Each file's bytes are compared with the head before the last of them is sent; a tar that breaks off is cut, not ended.

The root is the SHA-256 of `"zeros3-packages 1\n"`, then for each member in order of ecosystem, name and version `"member " ECOSYSTEM " " NAME " " VERSION "\n"` and for each of its files in order of paths
`"file " PATH " " KIND " " SIZE " " SHA-256 "\n"`, then for each lock in order of names `"lock " NAME " " SHA-256 "\n"`. A Go member's name is its module path, a Python member's its PEP 503 normalized name.
Kinds: `zip`, `mod`, `info`, `wheel`, `sdist`, `metadata`. `h1` is golang.org/x/mod/sumdb/dirhash.Hash1 of the zip's files, or of `go.mod` alone.

## Interval collections

`"intervals": 1` announces `/_zeros3/v1/intervals` ([operations](./OPERATIONS.md#interval-collections-annotations-and-variant-calls-read-by-region); section 16zj10). A collection is a file tree; each generation has
`intervals.json` (the head: layout, contigs, header, trailer, pages with their runs of items, items) and `data/SHA256` items (the imported file, and files of added lines). Also served below an owner's address.

`POST` makes the next generation: an import (`layout`, `source`) or changes of the head:

```json
{"intervals_version": 1, "tree": "UUID", "create": true, "expect": 0, "layout": {"preset": "tsv", "seq": 1, "begin": 2, "end": 3, "zero_based": false, "meta": "#"},
 "source": {"bucket": "lab", "key": "genes.gtf"}, "add": ["BASE64"], "add_from": [{"tree": "UUID", "generation": 2, "path": "more.vcf"}], "remove": ["LINE"],
 "remove_regions": ["chr1:1-1000"], "header": "BASE64", "parents": [{"tree": "UUID", "generation": 1}], "derivation": {"by": "ci"}, "dry_run": false}
```

The answer has `status` (`committed`, `unchanged`, `planned`), `generation`, `base`, `commitment`, `root`, `records`, `bytes`, `contigs`, `pages`, `pages_read`, `pages_written`, `added`,
`removed`, `head_bytes`, `item_bytes`, `items`. 400 `InvalidArgument`: an unsorted input (with its line), a line that names no interval, a name that is not UTF-8, a bound passed; 404 `NoSuchTree`; 409 `VolumeConflict`: `expect` is not the head, another change came first, or bytes that their digest does not name.

- `GET ?tree=UUID[&generation=G][&commitment=HEX]&region=R...[&header=1]` the lines that overlap each region, in order, each region's in turn; `&count=1` instead `regions` with `records`, `pages_read`, `bytes_read`.
- `GET /export` the generation's file; `/show[?pages=1]` the head; `/verify` every item and page against its digest, the order and the cuts; `/diff?tree=UUID&generation=G&with_generation=G[&with=UUID][&limit=N]` records added and removed (1,000 listed by default).

The root is the SHA-256 of `"zeros3-intervals 1\n"`, `"layout "` JSON `"\n"`, `"header "` SHA-256 `" "` bytes `"\n"`, for each contig `"contig "` length `":"` name `"\n"`, for each page
`"page "` contig first last max_end records bytes SHA-256 `"\n"`, then `"trailer "` SHA-256 `" "` bytes `"\n"`. A page ends at a contig's end, after a line (with its terminator) whose FNV-1a 64
modulo 65,536 is below its length, or at 8,192 records or 1 MiB.

## Histories: a scope with its versions

`"history"` in `root_transfer` announces that a server takes what a bucket or prefix holds, with all retained versions. The content goes
before, as for a snapshot (`/_zeros3/v1/root/snapshot?import=manifests`).

```text
POST /_zeros3/v1/root/history?hold=TOKEN   no body: no maintenance pass starts for two minutes, or until DELETE /_zeros3/v1/root?hold=TOKEN; repeat it to renew
POST /_zeros3/v1/root/history?ask=1        would it be taken? answers "present", "ready", or "manifests" with those of which the server has no copy
POST /_zeros3/v1/root/history              "imported", "present", or "manifests" with those that are not there with all their content
```

The body is gzip of JSON lines: `{"id", "bucket", "prefix", "bucket_created", "state_sha256", "versions": N, "objects": M}`, then N versions and M objects as
the archive's `state_sha256` covers them, in order of their keys, the versions of a key oldest first. The server computes the digest itself.

- 409 `ScopeConflict`: the scope holds something that the history does not continue. 403 `QuotaExceeded`: a budget has no room for all of it. Nothing has changed then.
- 503 `SlowDown`: another restore of the scope is going on. Ordinary writes to the scope get the same while it is committed.
- `scope.exact` in the answer compares the scope afterwards with `state_sha256`. A repeated request answers `present`.

## Decisions

`"decision": 1` announces `POST /_zeros3/v1/decision`, by which the members of a register agree on its value (section 16zl2, DF228). A client is the proposer; every member answers
for itself, from a file `decisions/NAME.zdr` (and `NAME.zdp` for a promise) that is synced before it answers.

```json
{"version": 1, "op": "prepare|accept|peek|state", "name": "app", "group": "<SHA-256 of the membership>", "ballot": {"n": 7, "by": "<32 hex>"},
 "value": {...}, "known": "<SHA-256 of a value the proposer has>", "next": {"n": 8, "by": "<the same>"}}
```

| op | what the member does | answer |
|---|---|---|
| `prepare` | promises the ballot if it is greater than every promise | `ok`, `promised`, `accepted`, `value` |
| `accept` | keeps the value if the ballot is not less than its promise; with `next` (same proposer, greater) promises that one too | the same |
| `peek` | nothing | what it accepted; a client that finds a majority alike has read the decided value |
| `state` | nothing, any group | its state, for `decide status` |

`value` is left out when it has the SHA-256 in `known`; `value_sha256` names it always. A member that holds the name for another group answers 409 `DecisionGroup`. The value of the
register of committed generations is `{"format": "zeros3-decision", "name", "group", "version", "previous": SHA-256, "members": [{"name", "endpoint", "store_id"}], "epoch", "writer",
"roots": [{"kind", "id", "generation", "commitment"}], "recent", "clients"}`. Requests may be repeated.

## Pool members

`"pool": 1` announces `POST /_zeros3/v1/pool`, by which a client asks a store about roots. The body names an operation and parts, each a snapshot or
one generation with its commitment (of a snapshot the SHA-256 of its descriptor):

```json
{"version": 1, "op": "verify", "parts": [{"kind": "volume", "id": "UUID", "generation": 3, "commitment": "HEX"}], "bases": [{"kind": "volume", "id": "UUID", "generation": 2, "commitment": "HEX"}], "from": 0}
```

| op | answer, beside `store_id` |
|---|---|
| `report` | `device` (equal for two stores on one device of one running system), `total_bytes`, `free_bytes`, `used_bytes` |
| `look` | `states`, by part: `held`, `absent`, `other` (something else has the name), `damaged` (the root cannot be read) |
| `describe` | `chunks` and `bytes` of the parts together, and `sample`: up to 256 chunks with the lowest digests |
| `sample` | `chunks`, `bytes`: how much of the given `sample` the store has |
| `verify` | reads the content, except what `bases` (by place, already verified) have. `bytes` read, `damage` if something is wrong; with `next`, repeat with `from=next` |
| `drop` | deletes parts if they are what the request says: `dropped`, `absent`, `other`, `busy`, `kept` (another pool records it here), or `head` for the newest of several generations |
| `trim` | retires old versions of pool catalogs |
| `fetch` | (`?op=fetch`) the member brings the parts itself from `source` (`endpoint`, `access_key`, `secret_key`, `region`: a grant), with `bases` by place and `workers`, as job `job`. The same request starts the job if the member does not have it, and answers `running` or, once, `moved` (`chunks_sent`, `bytes_sent`, `wire_bytes`) |

Since DF229 `report` also says `fetch: true`, and a request may name its `pool` (ID): `look` then answers `kept` by part, whether the store keeps
it for that pool, and `drop` does not count that pool's own hold. A store keeps the parts of every root that a catalog copy in its `zeros3-pool`
bucket records at its store ID and does not mark `drop`: retention passes over them and deletions refuse them (`409`).

**Grants.** An access key `ZG1` + base64url(JSON `{"src": holder's store ID, "dst": member's store ID, "parts": [...], "bases": [...], "exp": UNIX
seconds, "n": nonce}`) with the secret hex(HMAC-SHA256(holder's secret key, `zeros3 pool grant 1` NUL access key)) signs header-authenticated requests
with fixed payloads at the store `src`, until `exp` (at most 24 hours ahead). Admitted are `GET /_zeros3/v1/info`; `GET root` of a named volume or
tree, any generation, with `hold`; `DELETE root?hold=`; `GET`/`POST root/snapshot` for a named snapshot (`since` among parts and bases); chunks of
the parts' closure by `GET chunks/` and `POST /_zeros3/v2/chunks/fetch`. Everything else answers `403 AccessDenied`.

**Receipts.** `zeros3 pool eligible` writes `{"format": "zeros3-pool-receipt", "pool", "epoch", "seq", "root", "parts", "bytes", "rule": {"copies",
"max_age", "deep", "same_device"}, "copies": [{"member", "store_id", "domain", "device", "planned", "present", "kept", "verified", "counts", "why"}],
"counted", "eligible", "issued", "sha256"}`, the last the SHA-256 of the JSON with it empty.

Unknown fields and versions are refused. All may be repeated. The catalog is an ordinary object, `zeros3-pool/<pool ID>.json`, JSON with `"format": "zeros3-pool", "version": 1`, with
`epoch seq home` in the metadata `zeros3-pool`. It is changed at the home under `If-Match` with `seq` one higher, and then copied to the other members. A client
goes by the greatest epoch, then `seq`, that any member shows. A reader refuses versions and fields that it does not know.

## Owners

`"owners": 1` announces `/_zeros3/v1/owner`. `GET` lists all owners with the number of roots that have none (`unowned=1` names those), `GET ?owner=NAME-or-ID` shows one with
its roots, with `archive=1` also the generations and snapshots that an archive of it needs, record collections included since DF243 (`records:ID@GEN`). `POST` runs one operation:

```json
{"version": 1, "op": "adopt", "owner": "shop", "roots": ["bucket:docs", "volume:UUID=label"], "from": "other", "with_snapshots": true}
```

`op` is `create` (`name`, `note`; `owner` may be the new ID, which makes a repeated request harmless), `rename`, `adopt`, `release`, `checkpoint`, `detach` (`drop_history`, `abort_uploads`), `attach` (`rename`:
old names to new) or `delete` (`plan`). Refusals are `404 NoSuchOwner` and `409 OwnerConflict`. An interrupted `detach`, `attach` or `delete` is finished by the same request.

**A view of one owner.** Any request may be sent to `/_zeros3/owner/NAME-or-ID` + path, signed as sent. Roots of others do not exist there (404), a bucket name that the store has is `409 BucketAlreadyExists`,
and what is made is the owner's. Served are S3, `volume/*`, `capture`, `compose`, `export`, `append`, `operation`, `ranges`, `object`, `checkpoint`, `snapshot/{list,show,create,create-id,delete}`, `records/*` and `derive` (DF239: a list shows the owner's collections, an import there holds all it names; a run's series, inputs and output are the owner's) and `GET owner`; all else answers `501`.
Discovery there names `owner` and leaves out what is not served, `delta_sync` too. Ownership is looked up when a request begins. A detached owner has no view: `403` for S3, `409` for native requests.

**Record.** File tree with a version 8 UUID that begins `7a336f77`: `owner.json` (`format` "zeros3-owner", `version`, `id`, `name`, `note`, `created`, `state`, `store`, `checkpoint`), and per root a file `bucket/NAME` (percent-encoded),
`volume/ID`, `tree/ID`, `snapshot/ID` or `records/ID` (DF239): empty, or JSON with `label`, `created` (a bucket's, which is part of its identity) and what the last checkpoint found: `snapshot`, `generation`, `commitment`, `objects`. Other files in it are kept.
`store` is the store whose namespace has the buckets; in any other the owner is detached.

## Replicas: differences, checks, mending

`"replica": 1` announces the following; the formats are in `zeros3.go`, section 16zl.

```text
GET  /_zeros3/v1/capture?series=UUID&generations=1                 {"store_id", "name", "generations": [{"generation", "commitment", "captured"}]}
GET  /_zeros3/v1/root/snapshot?snapshot=ID&since=OLD[&hold=TOKEN]  the descriptor as its difference to that of OLD (ID itself: nothing, renews the hold)
POST /_zeros3/v1/root/snapshot?manifests=ID&since=OLD&from=N       the manifests that OLD does not have, as edits of those they replace
POST /_zeros3/v1/root/snapshot?import=manifests|snapshot&since=OLD  either of them for a server that has OLD; answers as without since
GET  /_zeros3/v1/root/check?volume|tree|snapshot=ID[&generation=N][&since=G|OLD]
POST /_zeros3/v1/root/mend                                         a bulk data frame; {"chunks", "stored"}
```

- A difference names the SHA-256 of the old and of the new descriptor. The receiver accepts nothing else: 409 `VolumeConflict` if its OLD is another one, 400 if
  the result is. A client then sends the snapshot whole. The old snapshot counts as complete; its manifests are not read again.
- A snapshot goes by its catalog if both servers have `"catalog"` in `root_transfer` and the source keeps it as one; many missing manifests then come as
  the edits described here. Otherwise it goes as a difference, and if that fails, whole.
- The nodes of a catalog are read, too. If one is damaged the answer names it and has an empty `commitment`: the rows below it are not known until it is mended.
- A check reads what the generation needs, or with `since` only what the older one does not have, from storage, without caches, protection sets or
  optimized bodies in place of parts. The answer is lines of JSON: `{"read": BYTES}` every two seconds, then the result with `store_id`, `commitment`, `nodes`,
  `chunks`, `bytes`, `damage` and up to 4096 `damaged` chunks and the places of `damaged_manifests`. A line with `error`, or no last line, is no result. A read-only server answers, too.
- A mend stores a chunk only if none of its copies can be read. Damaged manifests go through `import=manifests`.

## Many ranges of an object

Discovery announces `"ranges": 1`.

```text
GET /_zeros3/v1/ranges?bucket=B&key=K&r=OFFSET-LENGTH,OFFSET-LENGTH,...[&deflate=1]
```

answers 200 with the bytes of the ranges, one after the other, and the object's `ETag`. With `deflate=1` they are one raw
DEFLATE stream (RFC 1951), made for the answer. Ranges ascend, do not overlap and lie inside the object: at most 1024, and 64 MiB
in all; anything else is 400 `InvalidRanges`. All ranges are of one version of the object. An answer that breaks off is shorter than
its `Content-Length`, or, compressed, has no end of stream. The server proves the bytes against its chunks; a client that needs its own
proof brings digests, as streams do.

### Ordered streams

`zeros3 stream` keeps a stream as ordinary objects, so any S3 client can read one ([operations](./OPERATIONS.md#ordered-streams)):
`log/<offset>` (20 digits) hold the lines, in name order; `catalog` is JSON lines; `idx/<offset>` is the block index of a segment, a
sequence of frames:

```text
"ZSI1" | length of the rest (4 bytes, little-endian) | payload | 32-byte link
payload: offset in the segment | number of blocks (1 byte) | blocks | mark after them
block:   bytes | records | flags (1 byte) | mark | intervals | set size | set low bits (1 byte) | set bytes | set | SHA-256 of the bytes
flags:   0-15 number of intervals (at most 4), 16 lines before the first record, 32 no set was kept
mark:    0, or 1 | time | series length | series       (the record that the first line goes on with)
interval: lowest time less the last one's end (signed) | highest less lowest
link:    SHA-256(previous link | payload); the first is SHA-256("zeros3 stream index\n" header "\n" offset), header being the
         catalog's first line without its newline
```

Integers are unsigned varints unless noted, signed ones zigzag varints, times microseconds since 1970. A set is Golomb-coded: hashes (64-bit
FNV-1a, then `h ^= h>>32; h *= 0xd6e8feb86659fd93; h ^= h>>32`) are mapped to `[0, size << low)` by the high half of the product and sorted; of each
difference the quotient is written in ones and a zero, then the low bits. A segment's catalog row has the last link; a block may hold less than
its entry says, never more.

### State of a stream

`zeros3 stream state` keeps a state under `STREAM/state/NAME/` ([operations](./OPERATIONS.md#state-of-a-stream)): `catalog`, JSON lines (a header
with `zeros3_state` 1, the stream's ID and the spec, then rows `{"gen":...}` and `{"drop":[...]}`), and runs `run/<generation, 20 digits>-<SHA-256>`:

```text
"ZSR1" | blocks | set of ids (when the run has ids) | index
block:  entries, each: key length | key | value length | value
set:    ids in it | low bits (1 byte) | the set
index:  number of blocks | per block: size | SHA-256 of its bytes | first key length | first key
keys:   'k' key (latest) | 'w' window start as 8 bytes big-endian with the sign bit flipped, key (window) | 'i' id
latest: flags (1 byte, 1 = delete) | offset of the record | event time (signed) | value
window: records | numeric values | late records | if values: sum, least, greatest, each as length | decimal text
```

Integers are unsigned varints unless noted. A generation row names its runs with their SHA-256, size, where the index begins and its SHA-256,
and where the set begins and its SHA-256: the catalog proves the index and the set, the index every block. The set is coded as a stream
index's, over the ids' hashes; queries do not read it, a build does, to tell duplicates.

## Reading a generation of a file tree

Discovery announces `"tree_objects": true`.

**Files.** To `ListObjectsV2`, `HeadBucket`, `GetBucketLocation`, `HeadObject` and `GetObject` a generation is a bucket named
`tree-UUID-GENERATION`, and `tree-UUID` is the head. Keys are the paths of regular files; directories and symbolic links have none. ETags
name the file in its generation and are no digest of its bytes. Every other operation is refused with `AccessDenied`. A real bucket
of that name goes first, and a name without a generation is `NoSuchBucket`.

**Tensors.** `GET /_zeros3/v1/checkpoint?tree=UUID[&generation=N][&tensors=1]` returns the generation, whether the group is complete, and with
`tensors=1` a list of `name`, `dir`, `format`, `dtype`, `shape` and `parts`. `shape` is absent if the files do not say how the parts fit.
`POST` to the same path selects:

```json
{"tensors": [{"name": "h.0.weight", "from": [0, 512], "to": [4096, 1024], "as": "part"}, {"name": "h.0.bias"}]}
```

or `{"match": "^h\\.0\\.", "format": "safetensors"}` for whole tensors by `DIR/NAME`. `dir` and `format` in a box choose among tensors of one name.
The answer is a Safetensors file with a `Content-Length`; a connection that ends short of it means an error. `X-Zeros3-Generation`
says which generation it was made from. It is derived from what the files declare, and is no file of the generation. A tensor that does not
exist or is not one, a box outside its shape and a name used twice are refused with 400.

**Groups.** `POST /_zeros3/v1/checkpoint?tree=UUID[&generation=N]&group=1` with

```json
{"consumers": [{"name": "rank0", "tensors": [...], "priority": 0}, {"name": "rank1", "match": "^h\\."}], "buffer_mib": 128, "wait_seconds": 30}
```

makes a group: each consumer is what one POST of the paragraph above would select. The answer names the `group`, the generation and
its `commitment`, each consumer's `size`, and the plan: `demand_bytes` that the consumers would read one by one, `planned_bytes` that
the group reads once. `GET ?group=ID&consumer=NAME` is that consumer's file, byte for byte what its own POST returns, with a `Range` to
go on after an interruption; `X-Zeros3-Generation` and `X-Zeros3-Commitment` name the generation. A consumer is read by one request at
a time (409). `GET ?group=ID` describes the group and what happened so far (`read_bytes`, `reread_bytes`, `peak_held_bytes`, each
consumer's `state`: waiting, reading, done, gone). `DELETE ?group=ID` ends it; with `&consumer=NAME` a consumer that has not come is
given up. Unknown groups and consumers are 404 `NoSuchGroup`; more than 32 groups, or more than 1 GiB of buffers, 503 `SlowDown`. At an
owner's address a group is the owner's; a group of a tree the owner does not hold cannot be made.

**Restores** use `/_zeros3/v1/root` with `hold`, the bulk transport for map nodes and chunks, and ranges of the files above.

## Reachability endpoint

```text
GET /_zeros3/v1/reachability?bucket=<B>&key=<K>
```

This is a read-only ZeroS3 diagnostic endpoint used by structural inspection.

It derives reachability from the same authoritative root categories used by the
store's liveness machinery rather than from a persistent refcount index.

It is not intended as an S3 API.

## Maintenance endpoint

```text
GET  /_zeros3/v1/maintenance
POST /_zeros3/v1/maintenance
```

SigV4-authenticated like every request. `GET` returns the online maintenance
status of a server started with `-maintenance` (`enabled`, `running`, `passes`,
`options`, `last`). `POST` requests a pass and answers `202` with the status, or
`409 MaintenanceDisabled` when the server does not maintain its store. The pass
runs in the background; it is never executed inside the request.

## Lifecycle endpoint

The rules themselves are set by S3's requests on `/BUCKET?lifecycle` ([S3_COMPAT](../S3_COMPAT.md#lifecycle-rules)). Discovery: `lifecycle` 1.

```text
GET  /_zeros3/v1/lifecycle          state: {"enabled", "running", "passes", "buckets": [{"bucket", "rules", "due", "last": report}]}
POST /_zeros3/v1/lifecycle          202: look at every bucket now; 409 LifecycleDisabled where rules are not carried out (read-only stores)
POST /_zeros3/v1/lifecycle?plan=    {"bucket", "rules": {"Rules": [...]}, "at"} -> report; changes nothing
```

`rules` (the JSON of the AWS command line) and `at` are optional: the bucket's rules, and now. A report is `{"bucket", "at", "plan", "rules": [{"rule", "objects", "object_bytes", "versions", "version_bytes",
"delete_markers", "uploads", "upload_bytes"}], "scanned", "changed", "refused", "skipped", "next", "ms", "error"}`, with one entry for every enabled rule; zeros are left out except in `scanned` and `ms`.
A plan counts what is there now: an object that expires is not counted as a version as well. None of this is served below an owner's path; `?lifecycle` is.
Where rules have transitions (DF241) a plan also has `classes`: `{"STANDARD_IA": {"tier", "objects", "object_bytes", "versions", "version_bytes"}, ...}`, what
has each class other than `STANDARD` at the instant.

### Lifecycle of generations

Rules of generations of volumes, trees and record collections (DF241; [OPERATIONS](OPERATIONS.md#lifecycle-of-generations)). Discovery: `generation_lifecycle` 1.

```text
GET    /_zeros3/v1/lifecycle/generations          {"rules": {"format", "version", "rules": [...]}, "last": run, "next", "error"}
PUT    /_zeros3/v1/lifecycle/generations          the rules -> the rules as kept; 400 InvalidArgument and nothing changes
DELETE /_zeros3/v1/lifecycle/generations          204: no rules
POST   /_zeros3/v1/lifecycle/generations?plan=    {"rules", "at", "measure"} -> plan; changes nothing
POST   /_zeros3/v1/lifecycle/generations?run=     {"plan", "max", "at"} -> run
```

A rule is `{"id", "status": "Enabled"|"Disabled", "kind": "volume"|"tree"|"records", "owner": NAME, "root": ID, "noncurrent_days" (1 or more),
"newer_noncurrent"}`. A plan is `{"format": "zeros3-generation-plan", "version": 1, "store_id", "at", "rules_sha256", "roots": [{"kind", "id", "owner", "rule",
"generations", "head", "end": [gen], "held": [gen], "kept_as_newer", "not_due", "next"}], "ends", "held", "next", "released": {"unique_bytes",
"local_allocated_bytes", "local_coding_bytes", "remote_recorded_bytes", "protection_allocated_bytes"}, "released_complete", "issues"}`, where a gen is
`{"generation", "commitment", "created", "replaced", "due", "bytes", "why"}`. A run is `{"at", "rules_sha256", "by_plan", "removed": [{"kind", "id",
"generation"}], "kept": [{"kind", "id", "generation", "why"}], "left", "next", "ms"}`. A run with a plan of another store is refused. Not served below an owner's path.

## Change feeds

The committed changes of buckets, objects, versions, uploads and roots, in the order of the journal (DF224, section 16zs3). Discovery: `changes` 1. Also below an
owner's path, for the owner's buckets (each by its creation), trees and volumes.

```text
GET /_zeros3/v1/changes?bucket=&prefix=&after=CURSOR|from=oldest|now&limit=1000&wait=SECONDS   a page (application/x-ndjson)
GET /_zeros3/v1/changes?snapshot=1&bucket=&prefix=&versions=1                                    the scope's state at one commit
GET /_zeros3/v1/changes?status=1                                                                {"store", "oldest", "head", "retained_bytes", "folded_through", "keep_bytes"}
```

A page is a head `{"format": "zeros3-change-feed", "version": 1, "store", "oldest", "head"}`, events, and an end `{"end": true, "cursor", "through", "head", "events",
"more", "scanned"}`. An event is `{"seq", "i", "end", "op", "txn", "bucket", "key", "new", "old", "version", "upload", "created", "versioning", "lifecycle", "root"}`
with what applies; `new` and `old` are `{"version", "etag", "size", "type", "kept", "manifest", "archived_at", "reason"}`, the version being the S3 version ID
(the manifest's UUID), `kept` the ID of the retained row that holds the state from now on, `manifest` the manifest's SHA-256, and `archived_at` and `reason` those of
the retained row (DF230: a follower repeats them).

| op | means |
|---|---|
| `put` | `new` is the key's current object; `old` what it replaced, retained as `old.kept`. Without `old`, what it replaced (if anything) is not retained. `upload`: it completed that upload |
| `delete` | the current object went, retained as `old.kept` |
| `marker` | a delete marker (`new`) is the newest version of a key without a current object |
| `forget` | the retained row `version` is gone for good |
| `bucket`, `bucket-config`, `bucket-delete` | made (`created`); versioning or lifecycle rules from now on (`lifecycle` "": none); removed. A bucket without versions keeps its retained rows past its removal, and a later bucket of the name has them |
| `upload`, `abort` | a multipart upload began, or was given up (by a client or a rule); parts are not changes |
| `root` | a transaction published `{"kind": "tree"\|"volume", "id", "generation", "commitment"}` |

`(seq, i)` names an event: `seq` is the commit (a transaction's last part), `i` its place there. Events of one commit come in one page unless there are more than
`limit` of them; `end` marks a commit's last event in the scope, and every commit up to `through` was read. `snapshot=1` lists `bucket`, `upload`, `have` (a current
object) and with `versions=1` `kept` lines (retained rows, also of removed buckets) at one commit, and ends in its cursor; its events have that commit's `seq`.
`wait` (at most 60 s) holds an empty page until something of the scope is committed. A page reads at most 64 MiB of journal; `more` says to ask again.
Refusals: `410 ChangesExpired` (folded history: start again from a snapshot), `410 ChangesForeign` (another store, another journal, or a cursor ahead of this one),
`400 InvalidArgument`, `404 NoSuchBucket` (below an owner's path, a bucket that is not the owner's). Not for grouped journals (J2), which do take part in transactions over trees and volumes since DF228.

## Followers

A bucket of a second server that the source's change feed brings forward, commit by commit, with the source's identities: manifests byte for byte, version
IDs, retained rows (ID, time, reason), markers, prunes, versioning and lifecycle rules (DF230, section 16zl3). Discovery: `follow` 1; not below an owner's path.

```text
GET    /_zeros3/v1/follow[?bucket=]                  the followers, or one: {"bucket", "store", "cursor", "generation", "applying", "from", "confirmed", "check", ...}
GET    /_zeros3/v1/follow?bucket=&digest=1           {"store", "generation", "state_sha256", "versioning", "lifecycle", "follower", "unsettled"}
GET    /_zeros3/v1/follow?bucket=&state=1            source: the bucket's history (section 15n2) at one commit; X-Zeros3-Follow-Store, -Generation, -Cursor
POST   /_zeros3/v1/follow?bucket=&manifests=1        source: [{"key", "id", "sha256"}] of current or retained versions -> manifests (as root/snapshot sends them)
POST   /_zeros3/v1/follow?bucket=&history=1&store=&cursor=&generation=[&ask=1]   follower: a state to begin from or to be brought to
POST   /_zeros3/v1/follow?bucket=&apply=1            follower: {"store", "after", "cursor", "through", "head", "age_ms", "commits": [{"seq", "events"}]}
POST   /_zeros3/v1/follow?bucket=&checked=1          follower: {"generation", "state_sha256", "same"}
DELETE /_zeros3/v1/follow?bucket=                    the bucket stops following
```

The generation is a sequence number of the source's journal: every commit of the bucket up to it is applied, nothing later is claimed. Answers for a followed bucket
carry `X-Zeros3-Follow-Store`, `X-Zeros3-Follow-Generation` and `X-Zeros3-Follow-Confirmed-Age` (ms since the generation was last the source's newest commit). A
request may send `X-Zeros3-Min-Generation: N` (waits `X-Zeros3-Generation-Wait` seconds, default 5, at most 30, then `503 GenerationUnavailable`) and
`X-Zeros3-Max-Staleness: SECONDS` (`503` if the generation was not confirmed that recently). A view member (`ViewMember`) of a followed bucket names
`follow_store` and `follow_generation`; asked with `follow_generation` it is that generation or `503`. Writes to a followed bucket are `403 AccessDenied`, other
roots' writes into it `409 FollowerReadOnly`; its rules are not carried out there. Refusals: `409 FollowConflict` (not this follower's cursor or store, or parted),
`409 FollowContentGone` (the source pruned what a commit needs: bring it to the state again), `410 ChangesExpired`. Not for grouped journals (J2).

## Online repair endpoint

```text
GET  /_zeros3/v1/repair
POST /_zeros3/v1/repair
```

SigV4-authenticated. `GET` returns the state of online pack repair: `enabled`, `protected`,
`clean`, `all_checked_since`, `queued`, `unavailable`, `deferred`, `damaged`, `recent` and
counters, and where a metadata generation is kept also `metadata`: its number and time, when the files outside packs were last `checked`, `files_mended`,
`unrepaired` and `generation_faults`. `POST` with an empty body makes every pack due for a check; `{"packs":["<tier>/<id>"]}`
queues the named ones. It answers `202` with the status, `400` for another body, `404 NoSuchPack`
if a name is not a local sealed pack, or `409 RepairDisabled`. The work runs in the background.

## Versioning rules

Clients must use the advertised protocol identifiers rather than infer
compatibility.

For v1 JSON requests, send exactly:

```json
{
  "protocol": 1,
  "cdc": "gear-v1",
  "hash": "sha256"
}
```

where the request shape includes those fields.

A server/client should reject unknown protocol/CDC/hash combinations rather
than interpreting them approximately.

Bulk v2 is optional and independently advertised. Absence or incompatible bulk
advertisement means use the v1 transfer endpoints.

Future incompatible native-protocol evolution must use explicit versioning.

## Moving the served store

`POST /_zeros3/v1/handoff` is for `zeros3 handoff move -endpoint` and not for
remote clients. The payload must be signed: `{"dest": DIR, "instance": HEX,
"wait_ms": N}`, with the instance from the `HANDOFF.json` of the staging directory
`DIR.handoff`, which the caller has made on the server's machine. The reply is
newline-delimited JSON: `phase` lines, then one line with `report` or `error`.
Other requests see no error; those other than GET and HEAD may wait, and after 30 s
get `503 SlowDown` with `Retry-After`.

## Physical representation is never protocol state

Native clients must not rely on:

- loose chunk paths;
- pack IDs;
- pack offsets;
- record compression;
- locator internals;
- hot/warm/cold tier;
- compaction/repack state.

A logical digest can move between those representations without changing the
native protocol.

This is intentional: native protocol compatibility tracks logical content, not
one storage implementation.

## Independent-client guidance

A new client implementation should proceed in this order:

1. implement SigV4 using the vectors in `testing-harnesses/vectors/`;
2. pass Core Client Profile v1 for ordinary S3;
3. implement discovery;
4. implement CDC `gear-v1` exactly;
5. implement v1 negotiate/upload/commit;
6. verify all downloaded chunks locally;
7. add object-descriptor/fetch support for replication if needed;
8. add bulk v2 only after the v1 path is correct;
9. fall back to ordinary S3 when native discovery is unavailable.

The golden vector suite covers tricky raw-path/query/signing cases and should be
preferred over developing canonicalization only against friendly object names.

## Budgets

`GET /_zeros3/v1/budgets` answers, on a server with `-budgets`, the policy in force and its accounts, else 404 `NoBudgets`:

```text
{"version": 1, "error", "measure_error", "measurements", "measure_ms", "upload_slots", "uploads_active",
 "scopes": [{"name", "members", the limits, "used": {"bytes", "objects", "retained_bytes", "staged_bytes", "unique_bytes"}, "reserved": {the same},
   "over": [limits], "refused": {limit: count}, "deferred", "unique_since", "unique_measured_at", "uploads_active", "uploads_waiting"}]}
```

Any request that makes a root may be refused with 403 `QuotaExceeded` (do not retry) or 503 `SlowDown` (retry). In a batch it is the answer of the one item.

## Security considerations

- native endpoints require normal SigV4 authentication;
- source peers must never be trusted to assert chunk integrity;
- downloaded/fetched chunk payloads should be independently rehashed;
- clients should enforce advertised and local maximum sizes;
- a client-orchestrated relay avoids a server-side arbitrary outbound-fetch
  surface;
- endpoint discovery is capability detection, not authorization.

The current static-credential security boundary is described in
[../STATUS.md](../STATUS.md).

## Related documentation

- [../S3_COMPAT.md](../S3_COMPAT.md): ordinary S3 contract
- [ARCHITECTURE.md](./ARCHITECTURE.md): logical/physical storage design
- [OPERATIONS.md](./OPERATIONS.md): operator workflows
- [../BUNDLE_FORMAT.md](../BUNDLE_FORMAT.md): portable snapshot artifacts
- [../testing-harnesses/README.md](../testing-harnesses/README.md): black-box validation
