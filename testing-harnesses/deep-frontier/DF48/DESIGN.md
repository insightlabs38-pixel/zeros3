# DF48 design: mark memo and gate inputs

## Mark memo (`markMemo`, zeros3.go)
- Fact: a manifest's closure (chunk digests, lengths, object digest, size) is a pure function of its bytes, and a
  root names those bytes by SHA-256. An entry is created only from bytes read in an online mark and proven to
  hash to the key (by the pack record read, or hashed here for a manifest file), then decoded and validated by
  `analyzeManifest`. Key: the manifest digest. Value: the immutable `reachManifest`.
- Trust domain: process memory of the store that computed it. Never persisted, never shared, never used by
  verify, repair, offline GC, explicit maintenance or serving. No format change.
- Use: `MaintOptions.reuse` (unexported) is set by the runner for scheduled passes (tick, continuation, the pass
  after an optimizer slice); a kick (explicit request) and every direct `maintainOnline` call read everything.
  A reused closure replaces the manifest read only; snapshots, part lists, representation roots, authority bodies
  and their bases, the journal and every chunk presence/length check are read as before.
- Fresh slice: each mark reads the manifests whose `sha[0] % 8` equals the mark counter mod 8, so a damaged
  stored manifest is found within 8 scheduled marks (test: `TestDF48MemoDamageDetectedWithinRotation`).
- Safety: the live set equals the full read's for an intact store (test: every slice against the full scan over
  overwrite, snapshot, delete, prune, multipart, duplicate content, maintenance). With a damaged manifest not yet
  re-read, the reused closure still names exactly what the manifest named, so nothing it names is deleted; the
  difference to a fresh pass is only that deletion elsewhere is not refused until the slice reaches it.
- Lifetime: every mark builds a new memo from the manifests live at it (a deleted object's closure leaves with
  the next mark); a prune forgets the pruned manifests at once; any mark with an issue, or a scan error, drops
  the memo; budget 64 MiB (estimated bytes; beyond it a manifest is read every pass); `markMemoBytes = 0`
  disables it.
- Cost: resident ~415 B per single-chunk manifest (heap profile, raw/phaseA/memo-inuse.txt), plus the previous
  memo's map while a mark builds the next one; h48 small (100k): max live heap 169 -> 244 MiB (R6 failed). The
  budget estimate was raised after h48 from 264 to 414 B per single-chunk entry so that 64 MiB bounds what is kept
  (no h48 cell reaches the budget under either estimate). A compact arena layout (h48b) was rejected.

## Lean analysis
- `decodeBinaryManifestRows(data, false)` applies `decodeBinaryManifest`'s rules (one function) and returns the
  validated chunk rows without building hex strings; fuzz `FuzzDF48BinaryManifestRows` checks accept/reject and
  rows against the original decoder. `loadManifestBytesV` reports record-verified bytes, so they are not hashed
  again. Memo hits skip the locator lookups used to order reads; the uuid maps are pre-sized; issue subjects are
  formatted only for issues.

## Dirty gate inputs
- `maintIdleKey.policy`: TIER_POLICY.json stat stamp (inode, size, mtime; unreadable never matches).
- `maintIdleKey.due`: the time the youngest staging file the sweep left becomes sweepable; the gate runs a pass
  then. A negative gate remains permission to do nothing; it never reclaims.
