# LR945: bounded range coalescing on a shared byte pipe

- [WaRP, Oct 2026 preprint](https://arxiv.org/html/2610.29689v1#S3)
  selects contiguous merge groups with a serial-work/slowest-group objective.
  Section 6.1 uses a same-region 100 Gbit/s instance; Table 4 includes
  holdouts where saved GETs coexist with more total bytes and greater
  cross-region cost. Do not import the fit or its reported speeds.
- [ACOS 2.0, FAST '26 §6.2](https://www.usenix.org/system/files/fast26-baron-updated.pdf#page=10)
  overlaps a metadata prediction with authoritative validation and discards
  nonmatching data. Its low reported mismatch rate is not an estimate for
  predicting a ZeroS3 reader's next action.
- [ByteTier, FAST '27 prepublication §§4.1.2, 5.3.1](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-huang.pdf#page=5)
  prices wait, batch size and padding when forming write groups. Their
  object-store write mix benefited less than OLAP/block mixes. Transfer only
  the idea of charging extra bytes and separating workload classes;
  its WAL write batching is not evidence for ZeroS3 read widening.

Run `python3 planner.py` (stdlib). Each candidate covers the same auth
atoms, never joins across a synthetic domain boundary, and obeys per-batch
extra-byte and per-request span caps. An independent bitmask enumeration
confirms legal partitions in 1,344 cells. The model fixes FIFO admission
with 1/2/4/8 slots, 2/10 ms setup and 4/64 KiB per ms aggregate byte rate.
It checks both serial and full-overlap results against closed forms.
The oracle is best over legal contiguous partitions **for that model**
and dispatch order, not a global scheduling optimum or a measured result.

At two slots in the worst modeled case, the WaRP objective chose
6.50 ms and 61 KiB extra versus the reference 4.77 ms and 49 KiB.
The byte-floor correction alone misses that case. Comparing a shortlist
of at most six eligible plans under the same shared model reduces the
worst ratio in the two-slot lane from 1.364× to 1.172× and four-slot
from 1.280× to 1.091×. In the eight-slot lane with a fully work-conserving
common byte pipe, sending separate ranges already reaches the analytic
floor. This does not show a fixed nonmerge policy wins with independent
connection limits, throttling, heterogeneous setup, or cache effects.

Next: capture legal ranges from native CAR/TAR attempts; replay warmed
and cold batches under shared and per-connection bandwidth controls.
Measure foreground completion, fetched and authenticated bytes, requests,
cost, CPU and temp memory separately. Keep sparse and dense negatives,
and do not widen across independent content/digest authority or remove
authentication. MA3860 tests overlap separately, not merge selection.
