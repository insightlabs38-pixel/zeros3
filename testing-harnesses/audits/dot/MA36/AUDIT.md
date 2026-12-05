# MA36 source and experimental boundaries

A persisted locator run carries one fixed-size encoded record per physical location. A cursor keeps a buffered section reader, one look-ahead decoded record, and a slice of all locations for its current digest. The outer iterator merges these groups and keeps the original tier/age ordering. A safe allocation optimization can change *where encoded bytes live*, not where a record is considered usable.

- Cursor-owned scratch keeps the stock ReadFull and decode sequence; a reader that causes the slice to escape now escapes one reusable array per cursor, not one local array per row.
- Peek/Discard is a separate alternative. It decodes before advancing the borrowed buffer and converts partial EOF to unexpected EOF like ReadFull. No slice is retained past Discard. The ordinary 0–56 byte test exercises exactly that I/O contract with a byte reader. It is not a modified deployed store.
- Bounded reader capacity uses the smaller of 256 KiB and the actual row section length, including tails of small runs. The section itself and physical bound remain unchanged; this needs no global buffer pool, which might transfer memory pressure between concurrent scans.
- All rows still go through the same decoder, CRC and row check, physical rebinding, preference grouping, and fallback. No changes to persisted data, digest membership, selection or budget.
- Direct cursor timing includes a deterministic rolling output digest and exact differential replay. It is not a whole-maintenance benchmark. Real archive inputs use native small-object ingestion, history and snapshot state; the selected engine itself runs budgeted maintenance and checked signed readback.
