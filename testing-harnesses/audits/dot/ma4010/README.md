# MA4010: clean typed-journal projection decoding

A pristine DF110/111 patch with one producer stamp. Only existing
typed compact PUT/DELETE decoding is used; the previously unused
hex and predecessor objects no longer escape in this consumer.
The same fields, error propagation, framing, and protocol remain.

Four actual journal encodings passed all/root, prefix, absent,
stale cursor and reopen checks: JSON PUT+DELETE, compact1 PUT +
JSON delete, compact2 PUT+DELETE, and grouped J2 PUT+JSON delete.
Prior stamped-engine ordinary randomized/signed/producer passes
were retained by hash; only the corrected scope fixture reran.
All race targets, Linux amd64/arm64 builds and exact inverse passed.

[MA3994](../ma3994/RESULTS.md) contains the original allocation
measurements, not full signed request latency. MA4040 combines
this with the separately qualified sparse/hint changes from a
pristine owner; this patch is valid independently.
