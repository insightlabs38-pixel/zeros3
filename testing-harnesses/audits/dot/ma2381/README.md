# MA2381: can an active segment's quiet price become stale as snapshots expire?

DF85's rent price is keyed by segment sequence, size and whether the prior price used a quiet mark. That is enough when deletion appends active-segment data, which its existing test covers. Snapshot unlink is a legitimate release of roots without an active-segment append. The integrated-base audit pins incompressible data in a snapshot, retires current/history references, takes a quiet price, expires the snapshot and compares the cached price against a newly verified live set. A restart serves as the fresh-cache control; also check exact survivors. No change to production until established.

## Result

Confirmed on the untouched integrated DF84/85 engine. The active segment held the same 349,436 bytes and same sequence across snapshot removal. A newly verified mark priced its gain at 262,154 B, versus the cached 12,884 B, yet three ordinary quiet passes sealed/reclaimed zero. Age was advanced in the fixture, not waited in real time. A restart discarded the cached price, then sealed the same segment and reclaimed 357,300 physical bytes as reported; all surviving objects verified. The initial Go source-copy harness was corrected for go:embed and did not rerun any completed test. MA2383 checks a mark-generation fix and concurrent mark ordering separately.
