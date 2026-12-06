# DF46 design: deterministic cold layout and cold carry

No pack, record, dictionary or journal format changes. Old readers read every pack DF46 writes: the bytes are the
same codecs, and transported records are byte copies of records an older engine wrote.

## M1 · content-stable maintenance order (`packLead`)
- Problem (Phase A): maintenance carried packs in pack-number order (by ID), and rebalance grouped rewrites in
  (tier, ID) order. A pack ID is the digest of its bytes, and hot packs hold manifests with timestamps. So two
  ingests of identical content got different orders, splits and dictionaries, and different cold bytes.
- `packLead(entries, data)` is the digest of a pack's first live data record in physical order (no dictionaries,
  no manifests). `carryLivePacksOnce` orders doomed packs by (tier, lead, number). It loads each index once,
  where it was loaded before. `rebalance` sorts its steps by (tier, lead), so flush groups are content-stable.
  `classifyPackLead` returns the lead next to `packClass`, which stays unchanged.
- Within a pack, records keep their physical order, so a locality layout still survives. The order across packs
  was arbitrary before (ID order) and is arbitrary but stable now.

## M2 · cold carry (`coldCarry`)
- Invariant used: a cold LZRC record (codec 6) is a function of its bytes, the pack's dictionary *stream* (its
  decode defines the starting model) and the block size. Every block restarts from the dictionary, and other
  records play no part.
- `newColdCarry` (per carry, read-only once built) lists the live codec-6 records of the doomed cold packs that
  stay cold, with their pack's dictionary digest (zero: no dictionary). It holds open read handles. Nothing of a
  dead record is listed, read or retained.
- Families: `families(g, target/8, familyStored)` splits each cold group, in order. A source dictionary family
  of at least target/8 logical bytes becomes its own group, and the rest share the first group. With archive
  consolidation on, a family must also reach the consolidation size in stored bytes, so consolidated packs are
  not split again (`TestDF46ConsolidationNotSplit`).
- `keepDict(batch)`: when one family covers at least half the batch's logical bytes, its source dictionary
  record is read and decoded. It must match its digest, and its size must fit DF33's candidate bound
  (max(32 KiB, batch/16)). It then becomes the pack's dictionary, stream copied verbatim, and
  `selectNativeDict` is skipped. Otherwise the DF33 selection runs as before.
- `transport(sum, blk, blockLog)`: only for a record whose family dictionary is the very `*packDict` keepDict
  loaded. The payload is read, its header (block size, coder, dictionary digest) is checked, and it is decoded
  with the dictionary and checked against the record digest. Only then is it staged unchanged. Any miss
  (damage, another dictionary, other block size, read error) takes the ordinary read + encode path, which
  still tries every other copy. The staged pack is verified again by `publishPack` (every record decoded).
- Serial and parallel staging both consult it. `stagedRecord.logical` replaces `len(data)` so a transported
  record carries no decoded buffer. Results: `RecordsTransported`, `DictsKept` on repack and rebalance.
- `coldCarryEnabled` (default true) exists for the M1-only experiment arm and the `TestDF46ColdCarryTransports`
  off-arm.

## Lifecycle accounting
- Nothing persistent is added. coldCarry lives for one carry (open handles closed on return). No cache, so there
  is no invalidation or retention question: what is reused is the live record itself, still inside its pack's
  physical closure until the replacement is published.
- Cost moved: re-encoding (LZRC parse) and dictionary selection, for kept families. Still paid: one decode per
  transported record (as the old read path did), and the publish-time verify decode.
- Cost added: more cold packs when families of at least target/8 stay apart (bounded like planPackBatches
  tails). Measured in R8.
