# MA3592: clean optional current paging + emitted-prefix detach
Compose only MA3558's existing qualified paging and
MA3588's bounded emitted-prefix allocation. Intermediate
group comparisons visit immutable slices; each prefix
returned to the caller owns its short bytes. Exact live
underlying key/upload-ID markers and flat schema unchanged.
This is an alternative to the MA3558 patch, not a second
patch to stack on its producer stamp.

Eleven ordinary, ten runtime race, exact forward/inverse
and current producer, both Linux architectures. Long-key
backing proof plus genuine signed Unicode, multichar,
same-key pagination, stored restart, read-only and
part overwrite checks. MA3588 measured allocation benefits
on high repeat density, not a universal latency gain:
the near-unique control was slightly slower.
