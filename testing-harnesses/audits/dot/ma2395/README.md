# MA2395: exact pricing reuse under unrelated epoch churn

MA2390 invalidates an estimate when a complete mark changes. Test whether another complete mark with exactly the same per-record active-segment liveness may reuse the previous successful sample. Match full bits, not a summary count or digest. Hold immutable segment identity, quiet state, codec block size and successful sampling fixed; don't reuse failed samples, first observations or a changed liveness mask. Test actual snapshot publication and expiry of roots already live, pricing under changed block size, and the prior true-liveness-change control. Compare whole maintenance elapsed only descriptively; require sampler call receipts. This is a trial, not part of standalone MA2390.


## Result: retain the simpler MA2390 default

Sixteen completed marks following unrelated snapshot retirements invoked sixteen samples in the control and zero under exact-mask reuse. Aggregate elapsed time was 13.5 ms versus 2.7 ms in that test, about 0.67 ms saved per maintenance pass. A different compression block size forced repricing. Separate direct and after-mark liveness changes with the reuse policy **enabled** both produced the correct new price and reclaimed the unchanged segment on the eligible pass. Surviving objects verified exactly.

This supports the optimization in principle but not a default change: the sample is already bounded, the absolute gain here is small, and a new mask and state field would be additional maintenance complexity. The exploratory source and focused receipts are retained. MA2390's standalone validity fix remains independent.
