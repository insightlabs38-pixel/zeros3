# LR520: a low observed rate does not identify a slow link

The [BBR IETF draft](https://datatracker.ietf.org/doc/html/draft-ietf-ccwg-bbr)
distinguishes application-limited observations from those that can
estimate capacity. This model applies that one distinction to
ZeroS3's measured range-read throughput and existing piece/window
thresholds. It does not implement BBR or change the TCP stack.

With 180 MiB/s available but only 10 MiB/s offered, a naive periodic
EWMA falls to ~15 MiB/s after 12 samples. At 80 ms that changes the
modeled window from 16 to 4 MiB. A client-count or byte-pressure
gate can avoid learning from this quiet interval, but both can hold
an obsolete high estimate during a genuinely slower single wide
read. Counting clients also accepts many shallow small reads.
The two cases are not identifiable from delivered bytes alone.

Do not substitute either filter for native policy. A future test
would need measured pending demand, active progress coverage,
expiry and wider-read/preload controls, not just a more active
bandwidth estimate.
