# S3 compatibility

This document defines the ordinary-S3 contract ZeroS3 currently exposes.
ZeroS3-native content-transfer and maintenance extensions are specified
separately in [docs/ZEROS3_PROTOCOL.md](./docs/ZEROS3_PROTOCOL.md).

ZeroS3 intentionally implements a focused S3-compatible subset rather than
attempting full AWS S3 parity.

## Compatibility posture

The primary portable contract is **ZeroS3 Core Client Profile v1**.

An application that stays within this profile can use ZeroS3 through ordinary
S3 SDKs without knowing anything about CDC, CAS, packs, tiers, snapshots, or
the ZeroS3-native protocol.

`GET /_zeros3/v1/info` advertises:

```json
{
  "implementation": "zeros3",
  "core_s3_profile": 1
}
```

and `zeros3 probe -endpoint URL` distinguishes ZeroS3 from a generic
S3-compatible endpoint.

## Core Client Profile v1

| Area | Supported contract |
|---|---|
| Buckets | `ListBuckets`, `CreateBucket`, `HeadBucket`, `DeleteBucket`, `GetBucketLocation` |
| Objects | `PutObject`, `GetObject`, `HeadObject`, `DeleteObject`, `DeleteObjects`, `ListObjectsV2`, `CopyObject` |
| Versions | per bucket, on request: `PutBucketVersioning` (`Enabled`), `GetBucketVersioning`, `ListObjectVersions`, `versionId` on GET, HEAD, DELETE and copy sources ([below](#object-versions)) |
| Lifecycle | `PutBucketLifecycleConfiguration`, `GetBucketLifecycleConfiguration`, `DeleteBucketLifecycle`: expiration of objects, versions, delete markers and uploads ([below](#lifecycle-rules)) |
| Reads | one byte range; `If-Match` / `If-None-Match` |
| Writes | `Content-MD5`, `x-amz-checksum-{crc32,crc32c,crc64nvme,sha1,sha256}` (header or trailer), conditional PUT, append at `x-amz-write-offset-bytes` |
| Multipart | create, upload part, copy part, list parts, list uploads, complete, abort |
| Auth | SigV4 header auth; SigV4 presigned GET/PUT; aws-chunked bodies: signed, signed with trailer, unsigned with trailer |
| Addressing | path style always; virtual-hosted style when configured |
| Region | one configured server region |

The profile deliberately excludes IAM/STS, policy/ACL APIs, KMS/SSE,
tagging, CORS, notifications, Object Lock,
website hosting, requester-pays, replication configuration, SelectObjectContent,
and other AWS services/features layered around S3.

### Validated clients

The profile is exercised by the portable black-box conformance harness in
`testing-harnesses/profile/conformance`.

Recorded validation includes:

- AWS SDK for Go v2;
- minio-go;
- rclone on its dedicated interoperability path;
- independent golden SigV4, presign, and wire vectors under
  `testing-harnesses/vectors/`.

The same client-visible reads are tested over loose, raw packed, compressed
packed, hot, warm, cold, and mixed physical layouts. Physical representation
is not part of the S3 contract.

## Implemented operations

| Operation | Wire form | Current behavior |
|---|---|---|
| `ListBuckets` | `GET /` | S3-shaped XML; bucket names sorted |
| `CreateBucket` | `PUT /bucket` | idempotent for an already-existing bucket |
| `HeadBucket` | `HEAD /bucket` | 200 if present, 404 if missing |
| `DeleteBucket` | `DELETE /bucket` | empty bucket only |
| `GetBucketLocation` | `GET /bucket?location` | returns the server's configured region; `us-east-1` uses the empty constraint |
| `PutObject` | `PUT /bucket/key` | streaming body, metadata, content type, conditional writes, request checksums |
| `GetObject` | `GET /bucket/key` | streaming verified reads, metadata, single range, read preconditions |
| `HeadObject` | `HEAD /bucket/key` | same object metadata/preconditions, no body |
| `DeleteObject` | `DELETE /bucket/key` | idempotent current-object delete |
| `DeleteObjects` | `POST /bucket?delete` | up to 1000 keys, `Quiet`; per-key semantics, not an all-or-nothing transaction (natively there is [one](./docs/ZEROS3_PROTOCOL.md#transactions)) |
| `ListObjectsV2` | `GET /bucket?list-type=2...` | prefix, delimiter/CommonPrefixes, max-keys, continuation token, `start-after`, optional `encoding-type=url` |
| `ListObjects` | `GET /bucket` without `list-type` | as ListObjectsV2, going on from `marker`; `NextMarker` is given whenever the page is truncated |
| `ListObjectVersions` | `GET /bucket?versions` | versions and delete markers by key, the newest first; prefix, delimiter, max-keys, `key-marker`, `version-id-marker`, `encoding-type=url` |
| `PutBucketVersioning`, `GetBucketVersioning` | `PUT`, `GET /bucket?versioning` | `Enabled`; `Suspended` and MFA delete are refused |
| `PutBucketLifecycleConfiguration`, `GetBucketLifecycleConfiguration`, `DeleteBucketLifecycle` | `PUT`, `GET`, `DELETE /bucket?lifecycle` | rules by prefix and size, carried out by the server; transitions to `STANDARD_IA`, `ONEZONE_IA` and `GLACIER_IR` as tiers; tags are refused |
| `CopyObject` | `PUT /bucket/key` + `x-amz-copy-source` | COPY/REPLACE metadata, cross/same bucket, source ETag preconditions |
| `CreateMultipartUpload` | `POST /bucket/key?uploads` | persistent journal-backed upload |
| `UploadPart` | `PUT /bucket/key?partNumber=N&uploadId=ID` | replaceable part number, normal content integrity |
| `UploadPartCopy` | `PUT /bucket/key?partNumber=N&uploadId=ID` + `x-amz-copy-source` | full or inclusive `bytes=start-end` source range, source ETag preconditions |
| `ListParts` | `GET /bucket/key?uploadId=ID` | paginated part listing |
| `CompleteMultipartUpload` | `POST /bucket/key?uploadId=ID` | validates requested part order/ETags and re-chunks final logical bytes across part seams |
| `AbortMultipartUpload` | `DELETE /bucket/key?uploadId=ID` | aborts the live upload; repeated abort reports `NoSuchUpload` |
| `ListMultipartUploads` | `GET /bucket?uploads` | markers, max-uploads, prefix, delimiter/CommonPrefixes |

Single-request PutObject follows the implementation's 5 GiB ceiling.

### DeleteObjects details

`DeleteObjects` accepts at most 1000 keys and supports `Quiet=true`.

Each key goes through ordinary `DeleteObject` semantics:

- deleting a missing key succeeds;
- deleting an existing current object archives the replaced root into ZeroS3
  internal history;
- no chunk is synchronously removed from the CAS;
- reclaiming retired content remains a separate history-prune/GC/repack
  operation.

`DeleteObjects` is not atomic across keys; per-key failures are returned in
the result.

In a bucket that keeps [versions](#object-versions) an entry without `VersionId` leaves a delete marker, and one with it
deletes that version. Elsewhere a `VersionId` other than `null` is rejected for that entry.

## Object versions

`PutBucketVersioning` with `Enabled` makes a bucket keep the versions of its objects for S3 clients, as S3 does:

- Every PutObject, CopyObject, CompleteMultipartUpload and append makes a version and returns its `x-amz-version-id`. A DELETE without
  `versionId` leaves a delete marker, also where there was no object.
- GET and HEAD take `versionId`, with ranges and conditions; naming a delete marker is 405. A key that ends in a marker is 404 with `x-amz-delete-marker: true`.
- DELETE with `versionId` removes that version, or marker, for good. If it was the newest, the one before is the object again, under the ID and date
  it had. Deleting a version that is not there succeeds.
- `x-amz-copy-source: bucket/key?versionId=ID` works for CopyObject and UploadPartCopy: copying an old version onto its key makes it current again, and moves no content.
- A bucket with versions or markers left is not empty.

Differences from S3:

- **Objects from before have an ID of their own**, not `null`, and `versionId=null` names nothing. What the bucket had retained before it kept versions is not
  shown; `zeros3 versions` and `zeros3 restore` still reach it.
- **`Suspended` is refused** (501): a bucket cannot stop. Delete by ID, let a [lifecycle rule](#lifecycle-rules) end old versions and markers, or drop them with
  `serve -maintenance-keep-versions N` or `zeros3 versions prune`.
- A version is written as any object, so equal contents are stored once. A retained version costs its journal row and manifest.
- Several appends that were published together share one version; only the last of them returns an ID.
- [Native transactions](./docs/ZEROS3_PROTOCOL.md#transactions) and `zeros3 rename` refuse to change such a bucket.
- Operation IDs work as elsewhere; a repeated DELETE returns the marker it left. DELETE with `versionId` can be repeated as it is and refuses the header.
- Bundles, archives and replicas of a scope keep the version IDs, not the bucket's setting: enable it at the destination.

The first such bucket marks the store with the feature `objectversions`; builds before DF196 refuse it. Buckets that were not asked are as before.

## Lifecycle rules

`PutBucketLifecycleConfiguration` gives a bucket up to 1000 rules, which `zeros3 serve` carries out by itself:

| Action | What it does |
|---|---|
| `Expiration` with `Days` or `Date` | deletes the object, as a DELETE does: where the bucket keeps versions, a delete marker is left. A delete marker that is all that is left of its key goes at that age, too |
| `Expiration` with `ExpiredObjectDeleteMarker` | removes a delete marker as soon as it is all that is left of its key |
| `NoncurrentVersionExpiration` | removes versions for good `NoncurrentDays` after they were replaced, except the newest `NewerNoncurrentVersions` (1 to 100) |
| `AbortIncompleteMultipartUpload` | aborts uploads that began `DaysAfterInitiation` ago |
| `Transition` with `Days` (0 or more) or `Date` | from then on the object asks the tier policy for the class's tier: `STANDARD_IA` and `ONEZONE_IA` warm, `GLACIER_IR` cold (DF241) |
| `NoncurrentVersionTransition` | the same for retained versions, `NoncurrentDays` after they were replaced |

- **When.** As in S3 an age counts to the midnight UTC after the days have passed: made on the 1st at 10:30 with `Days` 3, an object goes at 00:00 on the 5th. The server
  acts within a minute of that, and at once on what is overdue when rules are set. `Date` is such a midnight, and goes on applying to what is written later. If several rules cover an object, the earliest counts.
- **Filters** are `Prefix`, `ObjectSizeGreaterThan`, `ObjectSizeLessThan`, and these in `And`; also the older `Prefix` outside of a filter. A size does not go with
  `ExpiredObjectDeleteMarker` or `AbortIncompleteMultipartUpload`, and `NoncurrentVersionExpiration` with a size leaves delete markers alone.
- **What ZeroS3 does not have is refused** with 501 `NotImplemented`, and the bucket keeps the rules it had: `Tag`, transitions to `GLACIER`, `DEEP_ARCHIVE` and
  `INTELLIGENT_TIERING` (S3 makes clients restore the first two before a read, and this store keeps every object readable: clients would skip them),
  `NewerNoncurrentVersions` in a `NoncurrentVersionTransition`, and any element it does not know. Ignored, they would delete too much.
- **Transitions move bytes, never objects** (DF241). An object or version whose transition is due asks for the colder of its tier policy's tier and the class's;
  the bytes move with the next placement pass (`serve -maintenance-placement`, `tier rebalance`), chunks that a younger object shares stay at the hotter tier, and
  reads are as before. ListObjects, ListObjectVersions and the `x-amz-storage-class` of GET and HEAD give the class that the rules give the object now. Without a warm
  or cold tier nothing moves. The first rules with a transition mark the store with the feature `lifecycletransition`: builds before DF241 refuse it.
- GET, HEAD, PutObject, CopyObject and CompleteMultipartUpload return `x-amz-expiration` for an object that a rule will end; CreateMultipartUpload and ListParts return
  `x-amz-abort-date` and `x-amz-abort-rule-id`.
- **A write wins.** What is overwritten, restored or no longer covered when its deletion is committed stays.

Differences from S3:

- **In a bucket without versions, too, an expired object is retained** by the store, as after a DELETE, and takes space until its history is pruned. `NoncurrentVersionExpiration` ends such history there as well: give both
  actions to get the space back. The content itself goes with the next collection (`serve -maintenance`, or `gc`).
- `NewerNoncurrentVersions` counts versions with content only, not delete markers. A replaced delete marker is as old as the oldest version still there that came after it: if that one went first, the marker stays longer.
- Versions and markers that carry the receipt of an [operation ID](./docs/ZEROS3_PROTOCOL.md#operation-receipts) stay while it can be asked for (24 hours).
- Bundles, archives and replicas do not carry the rules: set them at the destination.

The first rules mark the store with the feature `objectlifecycle`; builds before DF203 refuse it. `zeros3 lifecycle plan` says what rules would remove before they are set
([operations](./docs/OPERATIONS.md#lifecycle-rules)).

## Object integrity and ETags

ZeroS3 deliberately keeps several integrity concepts separate.

| Concept | Algorithm | Meaning |
|---|---|---|
| CAS chunk identity | SHA-256 | immutable logical chunk identity and read verification |
| Whole-object digest | SHA-256 | manifest-level end-to-end content digest |
| Single-part ETag | MD5(body) | S3 compatibility/cache validator |
| Multipart ETag | MD5(concatenated binary part-MD5s) + `-N` | conventional multipart ETag |
| SigV4 payload hash | SHA-256 / sentinel | authentication binding |
| `Content-MD5` | MD5 + base64 | optional request-body integrity |
| `x-amz-checksum-<algo>` | CRC32, CRC32C, CRC64/NVME, SHA-1 or SHA-256 + base64 | optional request-body integrity, verified, not stored |
| Journal/snapshot frame checksum | CRC32C | torn/corrupt metadata-frame detection |

The CAS digest is not an ETag, and the ETag is not used as the storage
integrity identity.

## Conditional operations

### PutObject

Supported write preconditions:

- `If-None-Match: *`
- `If-Match: "<etag>"` (quoted or unquoted accepted by the narrow parser)

The condition is revalidated at ZeroS3's locked namespace-commit boundary,
after payload ingest. Concurrent writers therefore cannot both successfully
commit the same create-only/replace-only condition.

A failed conditional request can leave unreachable immutable CAS content, but
does not publish the object root.

### PutObject at a write offset (append)

`x-amz-write-offset-bytes: N` on `PutObject` adds the body after the object's
current N bytes. It follows the S3 Express One Zone contract as far as this list
goes, and no further:

- N must equal the object's size, or be 0 for an absent object, which the request
  creates. Anything else is 400 `InvalidWriteOffset`. The size is checked again at
  the commit, so of several appends at one offset exactly one succeeds.
- `If-Match` and `If-None-Match: *` apply to the object before the append.
  `Content-MD5` and checksums cover the request body.
- A 200 answer means that the bytes are durable. It carries the new `ETag` and
  `x-amz-object-size`. The ETag is the MD5 of the whole object, as after one PUT of
  the same bytes, also when the object began as a multipart upload.
- Content type and user metadata are those of the object. An append can set them
  only when it creates the object.
- An append does **not** retain the object it extends as a history version: the new
  version begins with all of its bytes. A snapshot keeps the prefix it captured. An
  ordinary overwrite or delete retains the appended object as usual.
- Appends that wait for each other's commit may be published as one version of the object.
  Each answer is the one it would have had alone.
- S3's limit of 10,000 parts does not apply. One request carries at most 5 GiB.

A server without this support ignores the header and **replaces the object**. Send
it only to an endpoint known to support it, or use the native path
(`zeros3 append`, [protocol](./docs/ZEROS3_PROTOCOL.md#append)), which older servers refuse.

### Joining objects below the multipart minimum

`UploadPartCopy` keeps S3's 5 MiB minimum for every part but the last. To join or edit objects without it, use the native
[compose request](./docs/ZEROS3_PROTOCOL.md#composing-an-object); its result is an ordinary object.

### Retrying a write (`x-zeros3-operation-id`)

As in S3, an ordinary PutObject, CopyObject, CompleteMultipartUpload or DeleteObject
has no idempotency guarantee: a retry whose first reply was lost is a second write, and
replaces what others wrote in between. A client that sends the ZeroS3 header
`x-zeros3-operation-id` gets one, for 24 hours
([protocol](./docs/ZEROS3_PROTOCOL.md#operation-receipts)). S3 has the idea for
RenameObject only (`x-amz-client-token`), and other servers ignore the header: rely on
it only if the reply carries `x-zeros3-operation`.

### GetObject / HeadObject

Supported read preconditions:

- `If-Match`
- `If-None-Match`

The implementation intentionally does not implement the full HTTP conditional
request grammar. Comma-separated validator lists and weak validators are not
silently approximated.

### CopyObject

Supported source preconditions:

- `x-amz-copy-source-if-match`
- `x-amz-copy-source-if-none-match`

Date-based CopyObject source preconditions are not implemented.

### UploadPartCopy

`UploadPartCopy` streams verified source object bytes into the existing
multipart commit path and returns an XML `CopyPartResult` containing a quoted
part ETag and `LastModified`. A full copy or an explicit inclusive
`bytes=start-end` range is supported, up to 5 GiB per part. Invalid or
out-of-bounds ranges and failed ETag source preconditions publish no part.

Supported source preconditions are `x-amz-copy-source-if-match` and
`x-amz-copy-source-if-none-match`. Date-based source preconditions return
`NotImplemented`.

## Range reads

One byte range is supported:

- `bytes=start-end`
- `bytes=start-`
- `bytes=-suffix`

An unsatisfiable range returns 416 with
`Content-Range: bytes */<object-size>`.

Multi-range requests are unsupported and do not produce
`multipart/byteranges`.

## ListObjectsV2 key encoding

Without `encoding-type=url`, ListObjectsV2 emits normal XML-escaped values.

With:

```text
encoding-type=url
```

ZeroS3 additionally percent-encodes key-bearing fields bytewise and advertises
`<EncodingType>url</EncodingType>`.

Encoded fields include:

- `Key`
- `Prefix`
- `Delimiter`
- `CommonPrefixes/Prefix`

Encoding uses uppercase `%XX`; space is `%20`; slash is `%2F`; `+` is
never used for space.

Filtering, delimiter grouping, and continuation tokens operate on the original
key bytes, not the rendered encoding.

Any other `encoding-type` value is `InvalidArgument`.

This mode is the portable choice for arbitrary legal key bytes that XML 1.0
cannot represent directly.

## SigV4

ZeroS3 implements AWS Signature Version 4 with one configured static credential
pair and one server region.

Canonicalization is performed from the original request target rather than an
HTTP router-normalized path.

Covered edge cases include:

- repeated slashes;
- encoded slash;
- percent signs;
- plus versus space;
- Unicode;
- query sorting;
- metadata headers;
- virtual-hosted addressing.

### Header authentication payload modes

`X-Amz-Content-Sha256` supports:

| Value | Behavior |
|---|---|
| 64-hex SHA-256 digest | request is signed against that digest and the received logical body must match |
| `UNSIGNED-PAYLOAD` | sentinel is signed; SigV4 itself does not bind the body |
| `STREAMING-AWS4-HMAC-SHA256-PAYLOAD` | signed aws-chunked body with chained per-chunk signatures |
| `STREAMING-AWS4-HMAC-SHA256-PAYLOAD-TRAILER` | the same, then one checksum trailer signed by `x-amz-trailer-signature` |
| `STREAMING-UNSIGNED-PAYLOAD-TRAILER` | unsigned aws-chunked body (bare hex sizes) with one checksum trailer |

The aws-chunked modes require:

- `Content-Encoding: aws-chunked`;
- `x-amz-decoded-content-length`;
- valid chained signatures (signed modes);
- a valid final zero-length chunk;
- exact decoded length;
- in a trailer mode, `x-amz-trailer` naming exactly one known checksum, and a
  trailer of exactly that line, then `x-amz-trailer-signature` in the signed
  mode, then a blank line;
- no bytes after the final chunk or trailer.

Individual chunks are bounded, signed ones verified before their bytes are
released to the ingest path, and the decoded payload then uses the same
request checksum and object-ingest machinery as an ordinary body. A trailer
value counts only after the whole trailer, and its signature, verifies.

### Request checksums

At most one `x-amz-checksum-<algo>` value may be declared, as a header or by
`x-amz-trailer`; `x-amz-checksum-mode`, `-type` and `-algorithm` are not
values. A value is base64 of the big-endian digest and is verified against the
received bytes before the write commits: a mismatch is `BadDigest` and leaves
nothing published. `x-amz-sdk-checksum-algorithm` must name the declared
algorithm. An unknown algorithm is `NotImplemented`; two values, a malformed
value or a trailer without a trailer payload mode is `InvalidRequest`.

On `CompleteMultipartUpload` the header is a `FULL_OBJECT` claim over the
assembled object, verified before the manifest is published (a failed claim
leaves the upload in place). Composite claims (`<value>-<parts>`, or
`x-amz-checksum-type: COMPOSITE`) are `NotImplemented`. Checksums are verified
only: they are not stored and not returned (`x-amz-checksum-mode` on GET has no
effect), and per-part `Checksum*` elements in the Complete XML are ignored.

Recognized but **not implemented**: SigV4A/ECDSA streaming payload modes.
These values are rejected rather than silently interpreted as another mode.

### Presigned URLs

SigV4 query authentication supports presigned GET and PUT.

Required query fields are the usual:

- `X-Amz-Algorithm`
- `X-Amz-Credential`
- `X-Amz-Date`
- `X-Amz-Expires`
- `X-Amz-SignedHeaders`
- `X-Amz-Signature`

`X-Amz-Expires` is limited to 1..604800 seconds.

The built-in `zeros3 presign` command signs `host` and uses
`UNSIGNED-PAYLOAD`, matching the intended portable profile.

Session-token authentication is unsupported, so `X-Amz-Security-Token` is
rejected rather than ignored.

## Addressing

### Path style

Always available:

```text
http://host:port/bucket/key
```

A request line may hold the whole URL (`GET http://host/bucket/key`, RFC 9112 3.2.2), as the native client of the AWS
CRT sends it to a custom endpoint. The signature covers its path.

### Virtual-hosted style

Optional with:

```sh
zeros3 serve -vhost-base example.internal
```

which allows:

```text
http://bucket.example.internal[:port]/key
```

Bucket extraction happens after successful SigV4 verification from the
unmodified Host value. Requests outside the configured suffix continue through
path-style parsing.

ZeroS3 does not automate DNS or wildcard TLS configuration.

## Generations of file trees

`tree-UUID-GENERATION` and `tree-UUID` are read-only names for file trees in the store, such as model checkpoints
([protocol](./docs/ZEROS3_PROTOCOL.md#reading-a-generation-of-a-file-tree)). They are not listed as buckets. A real bucket with such a
name hides the tree, and one cannot be created while the tree exists.

## Multipart semantics

Multipart upload state is persistent in the same visibility journal model as
ordinary namespace state.

Completion:

- requires strict ascending part order in the completion request;
- validates part ETags;
- enforces the 5 MiB minimum for every non-final part;
- replays the selected logical parts through one fresh CDC pass;
- therefore does not preserve part boundaries as content-chunk boundaries.

The completed object's multipart ETag follows:

```text
MD5(binary_MD5(part1) || binary_MD5(part2) || ...) + "-" + part_count
```

and remains distinct from the single-part ETag rule.

## Intentional AWS deviations

ZeroS3 is S3-compatible within the stated profile, not behavior-identical to
AWS S3 in every corner case.

Current intentional deviations include:

- **CreateBucket is idempotent.** Re-creating an existing bucket succeeds.
- **One static identity.** No IAM/STS credential/session model exists.
- **One configured region.** There is no multi-region routing/signing model.
- **Versions only on request, and for good.** See [Object versions](#object-versions).
- **CopyObject date preconditions are absent.** ETag source preconditions are
  supported.
- **Same-key COPY self-copy is accepted.** ZeroS3 can publish a new current
  manifest/version rather than reproducing AWS's narrower rejection behavior.
- **Multi-range GET is absent.**
- **StorageClass renders as `STANDARD`** unless a lifecycle transition gives
  the object another class (DF241). Hot/warm/cold tiers are physical placement;
  a class is only what the rules ask of it, and `x-amz-storage-class` on a PUT
  is not taken.
- **Virtual-hosted style is opt-in for one configured base domain.**
- **ListMultipartUploads does not implement `encoding-type=url`.**
- **AbortMultipartUpload is not idempotent.** A repeated abort reports
  `NoSuchUpload`.
- **Multipart non-final minimum is fixed at 5 MiB.**
- **A part's chunk list must fit one journal record.** An `UploadPart` or
  `UploadPartCopy` whose record would exceed 8 MiB (about 90,000 chunks:
  1.37 GiB of content that cuts every chunk at the 16 KiB minimum, over
  5 GiB for typical content) is refused with `EntityTooLarge` before anything
  is recorded; an earlier part with the same number is kept. Smaller parts
  avoid it. Out-of-line part lists are planned.
- **Budgets are `403 QuotaExceeded`.** Only with `serve -budgets`; AWS has none. `503 SlowDown` if uploads in progress hold the room.
- **Out of space is `507 InsufficientStorage`.** AWS never reports it.
  `PutObject` and `UploadPart` are refused before the body is read when its
  declared length would leave less than the free-space floor (`serve
  -reserve-free-mib`, by default 1% of the filesystem within 4–256 MiB); a
  client sending `Expect: 100-continue` transmits nothing. Any write that meets
  `ENOSPC`/`EDQUOT` also answers 507 rather than 500, so SDKs do not resend
  the body. Nothing was committed; delete objects, abort uploads or collect,
  then retry. A declared length is an upper bound, so near the floor a body
  that would deduplicate can be refused.

## Deliberately unsupported S3 areas

The current implementation does not provide:

- IAM or STS;
- ACLs or bucket policies;
- KMS/SSE or object encryption;
- S3 storage classes;
- Object Lock/legal hold;
- lifecycle transitions to classes that must be restored before a read, and rules by tag;
- bucket/object tagging APIs;
- CORS;
- static website hosting;
- notifications/event configuration;
- AWS replication configuration;
- requester pays;
- S3 Select;
- suspended S3 Versioning, MFA delete;
- SigV4A/multi-region signing.

The positive operation table above is authoritative; absence from this list
does not imply that another AWS S3 operation is implemented.

Future enterprise or compatibility work may add capabilities where they fit the
architecture; this document intentionally states current scope rather than
permanently constraining future design.

## ZeroS3-native behavior is separate

Ordinary S3 clients do not need to understand:

- CDC or logical chunk hashes;
- loose versus packed CAS;
- pack compression/locality;
- hot/warm/cold physical placement;
- internal history;
- snapshots and forks;
- full/delta snapshot bundles;
- ZeroS3 delta synchronization;
- peer repair.

Large known-size writes may be stored directly into immutable packs, while
small/unknown-size and some internal transfer paths may initially use loose CAS
chunks. This physical choice is transparent through the S3 contract.

ZeroS3-aware clients can additionally negotiate logical chunks and transfer
only missing content. That protocol is documented in
[docs/ZEROS3_PROTOCOL.md](./docs/ZEROS3_PROTOCOL.md).

## Validation evidence

The S3 surface is covered by two complementary layers:

1. `zeros3_test.go`: white-box protocol, storage, crash, corruption, and race
   tests using only the Go standard library.
2. `testing-harnesses/`: black-box real-process validation using independent
   clients, including AWS SDK for Go v2 and minio-go.

Useful focused gates include:

```sh
scripts/validate.sh s3
scripts/validate.sh client
scripts/validate.sh vectors
```

The external harness module is deliberately separate from the dependency-free
root module.

See [testing-harnesses/README.md](./testing-harnesses/README.md) for the current
evidence map.

## Related documentation

- [README.md](./README.md): overview and quick start
- [STATUS.md](./STATUS.md): maturity, deployment boundaries, format versions
- [docs/ZEROS3_PROTOCOL.md](./docs/ZEROS3_PROTOCOL.md): content-native protocol
- [docs/ARCHITECTURE.md](./docs/ARCHITECTURE.md): logical and physical storage model
- [docs/OPERATIONS.md](./docs/OPERATIONS.md): operational procedures