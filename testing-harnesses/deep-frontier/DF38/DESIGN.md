# DF38 design · Managed remote repository and protected backups

Scope: F8-002 / F18-006 / F19-011 (a store copy loses remote bodies when the original collects). Written before
the confirmation lanes; changes after that point are listed at the end.

## 1. What can and cannot be protected
- An **unmanaged filesystem copy** of a remote-backed store makes no remote observation. No collector can both
  reclaim objects and protect bodies that an unknown copy may name. That limitation stays, with the warning, in
  docs/OPERATIONS.md, `remote` help and README. Bucket versioning is not a recovery path for the engine: an ordinary
  GET after a delete marker returns 404 and the engine never issues versioned GETs.
- A **managed backup** is announced: it is registered in the repository before it is acknowledged, and the
  collector deletes nothing it names.

## 2. Identities
| identity | where | meaning |
|---|---|---|
| store id | FORMAT.json, REMOTE.json `store_id` | logical store; part of the key root `<prefix>/<store_id>/` |
| repository id | registry `repository_id`, REMOTE-MANAGED.json | one managed key root (random 128 bit, set once by `remote manage -init`) |
| owner epoch + owner instance | registry, owner's REMOTE-MANAGED.json | which store directory may publish protection and delete; bumped by every takeover |
| location binding | owner's REMOTE-MANAGED.json (dev, inode of the store root) | detects a directory that was copied or moved; not a capability |
| backup id | registry entry, root manifest, artifact BACKUP.json | one immutable protected root (time-ordered, 128-bit random suffix) |
| generation | registry, owner's fence | monotonic registry version; every registry write is generation+1 |

## 3. Remote layout (disjoint namespaces under the key root)
- payload: `packs/<packid>.pack`, `bundles/<sha256>.zrb` (unchanged; content-addressed, never rewritten with other bytes)
- metadata: `meta/registry.json` (the only mutable object), `meta/roots/<backupid>.zbr` (immutable root manifests).
  `remoteObjectKeyOK` rejects `meta/`, so orphan payload collection can never select metadata.
- Registry: canonical JSON with a self-digest, the complete list of committed roots (not deltas), generation,
  previous digest, owner epoch/instance, repository binding (store id, bucket, prefix). ≤ 16 MiB, strict decoding.
- Root manifest: binary `ZS3BKRT1`, header (repository id, backup id, store id, created, local inventory digest and
  size), then sorted unique 73-byte entries (kind, 32-byte key id, object size, object SHA-256), then SHA-256 of
  all preceding bytes. Count is derived from the length with checked arithmetic. The registry entry repeats the
  manifest digest and size.

## 4. Roles (local REMOTE-MANAGED.json, fenced by store feature `remotemanaged`)
- **owner**: the only role that may offload, write the registry or delete. Valid only when the registry's repository,
  epoch and instance match and the root directory binding matches.
- **reader** (protected restore): remote reads only; `serve` refuses every non-GET/HEAD request and runs no
  maintenance; remote offload, collect, init, manage and backup create/release refuse.
- **artifact** (the captured backup directory itself): like reader. Copying an artifact does not create an owner.
- **unmanaged** (no file, legacy remote store): reads and offload as before; destructive collection is disabled
  (CLI refuses, maintenance reports why) until `remote manage -init`.
Old binaries refuse any store with the `remotemanaged` feature before modifying it.

## 5. Supported ownership contract
One serialized owner per repository. Every operation that publishes protection (backup create), changes the registry
(create, release, takeover) or deletes payload (collect, CLI or online) runs in the owner's store directory under its
store lock: CLI commands take the exclusive flock; online maintenance runs inside `serve`, which holds the shared
flock that excludes them. Registry writes use conditional PUT (If-None-Match: * to create, If-Match: <etag> to
replace); `remote manage -init` probes that the endpoint enforces both and refuses otherwise.
Outside the contract (stated, not fenced): a second process with the same credentials in another lock domain (a copy
on another host, an old binary given credentials), bucket lifecycle rules, administrators. The engine detects some of
these (epoch/instance mismatch, registry ahead of the owner's fence, location binding) and refuses destructive work;
it does not claim to prevent a credentialed foreign process from deleting. Credential separation is the real fence:
readers get read-only keys; only the owner holds delete permission.

## 6. Linearization and the collector invariant
- A backup is **protected** at the successful registry write that lists it (commit point) and **acknowledged** only
  after that write is read back and the owner's fence and the artifact's BACKUP.json are durable.
- Collector, under the owner lock: (1) local live set (F8-001 stub/sidecar gates, F14-001 reachability gate),
  (2) GET registry, validate digest, binding, epoch, instance and generation against the fence, (3) GET every root
  manifest, check digest and size against the registry, union the entries, (4) list payload, (5) delete only keys
  outside live ∪ protected, older than grace. Any failure in (1)-(3) deletes nothing.
- **Invariant:** registry writes and payload deletes of a repository happen only under the owner's lock, and the
  collector reads the registry after taking that lock. A root committed before a delete was committed under the
  lock earlier, so the read sees it (requires read-after-write consistency for one key, a stated provider capability).
- **Rejected design (counterexample):** read the root list, check a lease, delete later. A root committed between the
  read and the delete by a process that did not wait for the lease is deleted. A lease check before a DELETE is not a
  fence: S3 DELETE cannot be made conditional on another object. Hence the single lock domain, and refusal outside it.

## 7. Backup create (stopped owner store; staged, resumable)
1. Exclusive lock, open, require owner role and a valid registry (fence check). Require a complete live set (reachability).
2. Destination must be absent, or a staging directory of an earlier attempt. Copy every file of the store, tier
   roots resolved, sparse holes kept, excluding LOCK, tmp/ and the remote disk cache; rewrite REMOTE-MANAGED.json
   to role artifact; write INVENTORY (path, size, SHA-256, sorted) and fsync files and directories.
3. Remote inventory = keys of the copy's live stubs (stub magic + valid sidecar). Sidecars naming one key must agree
   on object size and digest; bundle members must lie inside the object. Each object is read back (streamed SHA-256,
   once per key, no cache) and bundle trailers are checked against the sidecars.
4. PUT the root manifest (If-None-Match: *); write the owner's fence intent; CAS the registry (generation+1, entry
   with manifest digest, inventory digest, counts); read it back; complete the fence; write BACKUP.json; acknowledge.
- Crash before the registry write: nothing protected, nothing acknowledged; rerun restarts the staging with a new id;
  the orphan manifest is metadata that collect removes after grace (never listed by the registry).
- Crash after the registry write: rerun finds the id in the registry, re-hashes the staged files against the
  registered inventory digest and completes the same backup (no second id, no release).
- Ambiguous registry write (lost response, 412 on retry): re-GET; our generation and digest present = committed.

## 8. Release, verify, restore
- `backup release -id`: owner, exclusive; CAS the registry without the entry (tombstone kept), then delete the
  manifest object. Bodies become collectable after grace unless live or named by another root. Explicit only; roots
  never expire.
- `backup verify -artifact D`: BACKUP.json, INVENTORY against every file, ROOT against the artifact's sidecars,
  registry entry, and every protected object read back. Read-only (no remote writes, no local writes).
- `backup restore -artifact D -dest R -mode reader|local|owner`: copies and checks every file against the inventory.
  reader: protected read-only. local: recalls every offloaded pack (verified), then removes the remote configuration;
  independent and writable. owner (disaster recovery or rollback): takeover, epoch+1, needs -previous-owner-stopped.
  The source repository is never written by reader or local restores.

## 9. Migration
`remote manage -init` probes conditional writes (If-None-Match create, then refusal of a second create and of a wrong If-Match, on
a probe key under `meta/`), refuses where a registry exists (never recreates one; a missing or unreadable registry
is an error, never "empty"), creates generation 1 and binds the owner. On a legacy store that already holds payload
it sets a local collection hold: collect stays disabled (offload continues) until each earlier unmanaged copy is
adopted (`backup create -from COPY`: a stopped copy of the same repository, captured and registered like the
store itself) and the operator lifts the hold (`-release-hold -confirm-no-unmanaged-copies`). `-init
-confirm-no-unmanaged-copies` skips the hold. Old binaries refuse the store (feature `remotemanaged`) before any
change; artifacts and restores keep the feature, including `local` restores (conservative; see IDEAS).
Release tombstones are capped at 4096 (oldest dropped; they only refuse id reuse and ids are time-ordered).
