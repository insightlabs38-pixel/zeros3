# MA3231: Sealed J2-only bounded expiry patch

Exact owner e2a62797; stamped engine ea5e29936e659ac7f3ae90cfa916089c439f3e07.
J2 owners with at least eight expiry candidates append existing abort
frames in groups of at most 16. J1 and tiny sets stay serial; the
128-item pass cap, size/age/prefix scope, stale-ID recheck and
release of the reader lock during the journal barrier remain intact.

Nine selected normal and race groups cover small/large gates,
original age/rule/retry, cancellation, acknowledged versus durable
replay, pre-ack cuts, and real online maintenance expiry with exact
survival of shared younger multipart and ordinary object bytes.
Both Linux builds, producer stamp and exact forward/inverse passed.
The shared-body test is not a physical chunk-reclamation estimate.

Clean J2 signed stress confirmed 1,440 exact write/readbacks.
With an added 1.2 ms delay per sync, median expiry finish was
381→26 ms and scheduled PUT p95 231→47 ms (duplicate stock
378/227 ms); four of four paired wins. No clear universal no-delay
benefit. 128 expirations used 8 instead of 128 journal barriers,
and 10,752 instead of 26,112 logical J2 journal bytes measured in
MA3221. In-flight cancellation can still finish a whole group.
No new journal format or owner-branch change. Keep this reusable
patch separate from the routine combined performance portfolio.
