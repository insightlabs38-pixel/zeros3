# MA1196: spare-slot estimate hit the next-slot eviction check

**Cause observed; do not ship the one-slot estimate as a hard guard.**
The unchanged split's last accepted write can leave used bytes below the
cap but fewer than one slot free. Stock invokes eviction again *after*
each write, checking room for the next slot and targeting 90% of the cap.
For Pingora 2 MiB this happened with charge 2,085,592, next slot 16,392,
cap 2,097,152. One pass removed the entire 593,920-byte zlib peer, not
because a demand read or a seed wrote it out.

Leaving one extra slot replaced all 12 active-scan evictions with zero
in the one-scan tests (stock 12, original split 12). Across both caps
and families, both peer and same-archive prefix revisits hit disk on
every request, with zero return GETs. Pingora tail also stayed at zero.
Curl tail fetched 27,556 bytes on each of two passes per cap, compared
with zero for the original split and 972,616 combined bytes for stock.
The split remains unable to predict arbitrary interior revisits.

All 2,628 signed comparisons across 36 stores and final deep verification
passed. Accounting here uses charged sparse-page bytes; logs also record
physically allocated bytes separately. MA1198 checks whether concurrent
scans can invalidate the same initial spare-space estimate.
