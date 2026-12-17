# DF47 design: reuse-preserving repack under a live-content contract

No pack, record, dictionary or journal format changes. Every record DF47 writes is a byte copy of a record an
older engine wrote, or a record the old coder writes; DF46 and older readers read the result (`raw/oldreader.txt`).

## Physical lifetime (Phase A)
- Hot/warm repack (gc + repack, online maintenance, rebalance into warm) read, decoded and re-encoded every live
  record. DEFLATE (codec 1) and raw (codec 0) records came out byte-identical; DF35 preset records (codec 4) were
  re-coded because their pack's small-record context was re-selected each pass. Cold carry (DF46) copied LZRC
  records under a kept dictionary, but raw records of cold packs were re-tried through LZRC and DEFLATE.

## M1 plain carry (`transportPlain`, `carried`)
- A codec-1 record is a function of its bytes and the coder; it decodes alone. A replacement that would code it
  alone (not cold LZRC, not over a restartable block size, not small enough to take the pack's preset context)
  copies it. Raw records copy only from a pack whose writer compressed (some record is not raw): DEFLATE failed
  1/16 on it and would again. Into cold, a raw record copies only from a pack with the very dictionary kept.
- Proof: each copied payload is decoded and checked against its digest before staging (the read the old path
  did; only the encode is saved), and `publishPack` decodes and verifies every staged record again. A miss
  (damage, read error) takes the old read path, which tries every other copy, then 13d3 isolation.
- `repack -recompress` (`packEncoding.recode`) re-encodes everything: the explicit refresh of old encodings.

## M2 preset keep (`keepPreset`, `transportPreset`)
- A codec-4 record depends only on its bytes and its pack's preset context (codec 5, stored raw). When one source
  family holds >= 1/2 of a batch's small-record bytes, the batch has >= 64 small records and the family kept
  > 3/5 of its source preset bytes, the replacement keeps that context (both copies) and copies its records;
  other small records are coded against it as before (encodePreset must beat the independent record).

## Live-cover contract (`liveCovered`, `ctxCover`) -- applies to DF46 dictionaries too
- A context chosen afresh is drawn from the batch's live records. A kept one may hold bytes of records deleted
  since: DF46 kept such dictionaries unchecked (h47/dev audit: deleted-only windows in kept dictionaries).
- Rule: every byte of a kept context lies in a 16-byte window that occurs in a live record the replacement
  carries, or in a joint (a live record's suffix followed by a live record's prefix, each < 16 bytes: DF33/DF35
  concatenate samples). Otherwise the context is refused and selected afresh (the incumbent path).
- The family's live records are decoded once (parallel) and checked against their digests; their payload
  digests let transport skip a second decode for byte-identical payloads. Publish still verifies everything.
- D46-I9: with retention > 3/5 a kept dictionary may be as large as srcLogical/16 (its source's bound).

## Lifecycle accounting
- Nothing persistent added; no cache. The carry lives for one repack (open handles of doomed packs, closed on
  return); `verified` is per carry. Only live records are listed; dead records are never read for reuse.
- What is reused: live records' bytes inside their packs' physical closure until the replacement publishes.
- What the contract costs: a kept context that held deleted bytes is no longer kept, so those families are
  re-encoded (the pre-DF46 cost), plus one decode pass for the check when it fails.
