# Follow-ons

- Queue notification can be decoupled without new durable semantics, but
  the measured modes trade completion latency against ordering-induced
  differences in the next group size. Avoid an adaptive heuristic until
  the target device and workload establish a real payback.
- Preserve the two independent previews separately: MA169 changes grouped
  I/O; MA170 changes successful follower notification. Finishing the
  synchronous owner asynchronously would alter ownership, panic and
  store-close contracts and is not justified by these receipts.
- Leave the J2 path here for now. Audit portable full/thin snapshot
  inventory allocation and duplicate manifest verification, which may
  improve memory and CPU without touching journal ordering or disk format.
