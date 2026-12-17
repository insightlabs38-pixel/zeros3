# MA4806: reuse restore preparation records, experimental

Both experimental arms use the same bounded window. The test
only switches reuse of preparation records; both channels
remain freshly allocated. Stock/reuse matched over six
legacy/paged × width 1/8/64 pairs, each with four real signed
restore rounds including resumed keys, conflict and deletion.
Normal and race were exact; no enabled production change.

The isolated run created 20,000 records in each arm:
14,720,000→4,480,000 bytes allocated, and 60,000→40,000
allocations (both controls, four rotated rounds, normal
and race). This is the record-plus-channel setup only, not
total restore or peak RSS. The record is cleared only after
its preparation goroutine closes ready and synchronous
commit/rewitness returns. Channels are not recycled.
