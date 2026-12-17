# MA4592: ordered registry intersection avoids an allocation

For 32,768 active refs and the production 4,096-tombstone control,
the 10.60 MB native sealed JSON round-tripped exactly. The isolated
validation median moved from 7.98 ms and 3.49 MB allocated to
3.69 ms and zero observed allocation per call. With one late
tombstone it was 7.54 -> 3.62 ms; the adaptive search was 3.33 ms
but noisy and not selected. With none it was 7.33 -> 3.27 ms.
These are rotated ordinary validation loops, not an improvement
claim for JSON decoding, registry I/O, or backup-wall latency.

All controls retained exact accepted bytes and the same invalid,
duplicate, out-of-order and cross-roster errors under normal/race.
The 32,768-tombstone test is only a wire-bound stress case:
production retains at most 4,096. Choose the simpler monotonic
walk; MA4618 is its clean standalone qualification.
