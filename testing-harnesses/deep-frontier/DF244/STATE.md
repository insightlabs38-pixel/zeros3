# DF244 state

- Status: ACTIVE. Contributor slot 1 of group DF244-DF247; DF247 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df244-2bb5ff8c9bf0. Lease claimed 2027-01-01T02:08:00Z, expires 2027-01-01T04:38:00Z.
- Baseline pin: research/next fb8fe5649107d1bd2f06633dc3c3a3bb07aae2e5 (DF240_COMPLETE DF241_COMPLETE DF242_COMPLETE DF243_COMPLETE
  DF240_DF241_DF242_DF243_INTEGRATED, all leases released), engine blob 6f5741f0. Gates there (DF243 raw/gate.txt): fast PASS 276 s;
  authority FAIL on TestDF236RecordsOnline (fixture), then a focused correction (40 of 40): not a clean authority run.
- Predecessor slot DF240: DF240_READY 57ad3602, released, integrated in the pin. No recovery needed.

## Selection
- Gap: a collection (16zz4) holds opaque bytes; no schema, no field is readable alone, no order of typed keys, nothing refuses a bad row.
- Compared: (A) schema and rows in one map under one root, the root naming the schema; (B) a wrapper that names a committed
  generation; (C) separate roots for schema and rows, tied by 16zx. Taken: A. One rename commits schema and rows; export, archive, capture,
  fork, retention, gc and mend see one root and one map as today. B needs a second root per batch, C needs DF246.
- Row layout, model on real rows (bytes/row raw; deflate 64K): taxi JSON 405;30.7, TLV 126;27.2, bitmap 110;26.2, bitmap + decimal-coded
  floats 53;20.9, offset directory 55;21.0, columnar leaf groups 51;21.6. Same order on OWID (67 fields) and StackExchange. Taken: bitmap.

## Format contract (for DF245, DF246, DF247; section 16zz6, names may still move, bytes should not)
- Root: ZS3RECRT version 2 = version 1 with, between tree reference and note, u32 schema number | schema SHA-256 | u64 rows. Version 1
  roots and nodes stay byte-identical; only a version 2 root is typed, whatever keys an opaque map holds. Store feature "recordstyped".
  A collection is typed from its first generation or never. The untyped batch refuses a typed collection.
- Map keys (ZRN1 unchanged): 00 | u32be n: schema n (1..head) ; 10 | tuple: row ; 20 | u32be field ID | tuple: a large field's bytes.
  Other first bytes are refused (free for later partitions, such as indexes in the same root).
- Tuple = primary key fields in key order, each: int/uint/timestamp(us)/decimal(unscaled): tag 20+n or 20-n (hex; n = magnitude bytes, 0..16) |
  n bytes big-endian, complemented if negative; float32 38 / float64 39 | IEEE bits, sign bit flipped, or all bits if negative;
  bool 3a / 3b; binary 04 / text 05 | bytes with 00 as 00 ff | 00. For indexes only: missing 01, null 02. Order of bytes = typed order
  (floats: -Inf .. -0 < +0 .. +Inf < NaN; one NaN). Integers of every width and sign share one encoding.
- Row = uvarint schema number | states | values of the writer schema's non-key fields in ID order. States, LSB first, zero padded: no bit for a
  field that is neither nullable nor optional, 1 bit if one of them (1 value), 2 bits if both (0 missing, 1 null, 2 value).
  Values: signed and timestamp zigzag uvarint; uint uvarint; bool 1 byte; decimal zigzag uvarint of the unscaled value; float32 4 bytes LE; float64:
  byte e (0..22) and zigzag m where v = m/10^e, least e, |m| < 10^15, else ff and 8 bytes LE; text, binary: uvarint len<<1, bytes; large:
  uvarint len<<1|1, SHA-256. While a row is over 1024 bytes its longest text or binary field above 128 bytes goes large (ties: lowest ID).
  So key and row bytes commit to the whole row; row identity = SHA-256(u32be len tuple | tuple | row).
- Read: a row decodes by the schema it names, then resolves by field ID to the generation's schema: widened, or for a field younger than the row
  its frozen initial value, else missing. IDs are never reused. Absent, null and value are three states.

## Next
1. Engine section 16zz6, tests against an independent oracle. 2. Independent Python codec. 3. Lab on taxi, StackExchange, OWID, CIFAR.
