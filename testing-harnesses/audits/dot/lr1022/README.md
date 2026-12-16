# LR1022: a 512 KiB probe is cheap in requests, not necessarily bytes

On eight byte-verified PAR1 fixtures, 4/16 KiB fits four footers,
64/128 KiB fits six, and 256/512 KiB fits all eight. In this panel
512 KiB never wins on call count over 256 KiB, but raises aggregate
excess wire payload from 917,362 to 1,813,036 bytes. Even 256 KiB
returns all four small objects, whose footers are only 658–3,151 bytes.
Relative to an 8-byte suffix plus exact body, the 256 KiB probe on
the largest two footers needs an avoided RTT of about 6.7–10.1 ms at
100 Mb/s before its excess bytes pay back under a serialized model.
Against HEAD/trailer/body there is one more RTT of potential saving.

The transfer time for excess bytes scales inversely with bandwidth, the transfer and latency
model excludes server work, and these eight fixtures are not a fleet mix.
An 8-byte suffix is the size-discovery control: it removes HEAD without
large overfetch. Use a saved immutable version or a verified matching
validator for the follow-up; do not combine ranges from different
versions. No shared server cache, HEAD/API interoperability, payload
workload, or disk timing was measured. ZeroS3's pinned suffix handler
clamps size and emits Content-Range in the partial path by inspection;
native request replay remains distinct from this calculation.

The [Sirius implementation](https://raw.githubusercontent.com/sirius-db/sirius/main/docs/super-sirius/optimizations.md)
documents a 512 KiB probe and an open-local stash. Its body re-GET can
cost more than the optimized missing-prefix assumption here.
[Parquet's proposed modular footer](https://github.com/apache/parquet-format/pull/623)
and the [design](https://github.com/Jiayi-Wang-db/parquet-footer-bench/blob/experiment/list-statistics/footer-pages/PROPOSAL.md)
motivate later directory and module replay rather than expanding this
PAR1 result to PAR3. [Oasis](https://www.vldb.org/pvldb/vol20/p941-dann.pdf)
overlaps downstream decoding, not the range bind. No borrowed speedup
or ZeroS3 format recommendation.

From this directory run `python3 probe.py`; the neighboring stage
manifests identify the four repository and four writer-produced files.
