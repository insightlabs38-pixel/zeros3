# DF52 design: pack format 2 (compact record framing)

## Format (zeros3.go section 4c, `packFormatV2`)
Format 2 is format 1 with one change: the record header in front of each payload is 16 bytes, not 44.

| region | format 1 | format 2 |
|---|---|---|
| pack header | `ZSPK`, u16 version 1, 10 zero bytes | same, version 2 |
| record header | sha256[32], logical u32, stored u32, codec u8, 3 zero | sha256[0:8], logical u24, stored u24, codec u8, 1 zero |
| index entry (52 B) | sha256, off u64, stored, logical, codec, 3 zero | unchanged |
| footer (64 B) | version, count, index offset, body sha256, index CRC, CRC | unchanged except version 2 |
Header and footer versions must agree. Body identity (pack id = SHA-256 of header + records + index), index
CRC, contiguity rule (`off = previous end + header size`), codec length rules and every codec payload are
unchanged. Lengths fit u24 because a record is at most 256 KiB (`maxPackedChunkBytes`).

## Authority and repair
- The full content address stays the identity: every read and verify decodes the payload and hashes it
  (`decodePackPayloadD`). Header bytes never authenticate content in either format.
- The header binds a record to its index entry: the 8-byte anchor plus lengths and codec must match the entry
  (`packRecordHeaderOK`). Wrong mapping, swapped lengths or a stale index are caught before decode, as before.
- Index loss: the records stay self-describing. A scan from the pack header recovers each record's lengths and
  codec, decodes it (dictionaries first, as builders place them) and derives the digest from its content; the
  anchor cross-checks it. `df52ScanRecords` (test oracle) does this without reading the index and matches the
  index exactly on maintained packs. Format 1 offered the digest directly but no engine path rebuilds an index
  from headers (sealed segments only, which stay format 1).
- Payload loss: the index still names the lost digest (unchanged); the header anchor names its first 8 bytes.

## Admission and fence (no maintenance-time format move)
- `packhdr2` store feature. A new store records it at creation (`ZEROS3_PACK_FORMAT=1` opts out); older
  builds refuse such a store by name before mutating it (TestDF52OldBuildRefuses, DF51 binary).
- The pack builder writes format 2 iff the store has the feature. Routine maintenance never adds it (G1
  invariant `format-stable-under-maintenance` holds).
- Migration of an existing store: `zeros3 repack -apply -pack-format 2` records the feature durably first
  (hook `pack-format-fence`), then also selects every format 1 pack holding a live record. Interrupted at any
  point (15 SIGKILL cuts), the store opens, reads exactly and a rerun completes.
- Mixed stores: both formats coexist; per-pack format lives in `packInfo.v2`, `packEntry.v2`, the locator run
  pack entry (byte 2, previously zero) and the locator generation binding (from the pack's own header).
- Remote stubs keep the pack header with only the magic replaced, so a stub records its pack's format; the
  overlay rebuilds the header from the stub (format 1 stubs are unchanged). Unknown versions are refused.
- Legacy copy (`zeros3 legacy-copy`) drops the fence from its fresh destination and writes format 1.
- Rollback: older builds cannot read format 2 packs. The format-independent path is a snapshot bundle export
  (BUNDLE_FORMAT.md v1 carries logical content only) imported by the older build.

## What stays format 1
Small-object segments (raw ingest groups, 44-byte headers carrying the full digest for torn-tail recovery)
and the packs they seal into; maintenance rewrites them into format 2. Pricing constants used for planning
decisions (`packRecordBytes`) keep the format 1 size (conservative); reported estimates use the writer's size.
