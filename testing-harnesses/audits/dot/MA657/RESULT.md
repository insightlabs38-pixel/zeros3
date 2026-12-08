# MA657: signed scattered reads do expose stock DF55's physical quota gap

4,608 exact 4 KiB signed loopback responses on six official archive blobs, after independently proven offloads. ext4, cold scatter and clustered, 512 KiB / 2 MiB / 4 MiB cache. Ordinary prefetch and private demand-only control, two repetitions per case. Physical receipts after ahead work settled.

- Default scatter at **512 KiB**: 491,760 engine charge vs 561,152 allocated (+7.0% above nominal). Default scatter at **4 MiB**: 4,098,000 charged vs 4,284,416 allocated (+2.15% above nominal). 2 MiB reaches cap exactly despite an undercount. Cluster is under each cap (even at 512 KiB, 507,904 physical).
- The demand-only control leaves the same charged/physical bytes and writes in these receipts, despite 165 vs 228 scatter remote GETs at identical transfer bytes. Not evidence that disabling prefetch is a general user improvement, and not a fix for the quota gap.
- Initial synthetic 18–19% observations were a wider bound; now a smaller discrepancy is reproduced on signed, real-object reads. Dense verified fills stayed conservative separately. This is resource accounting, not loss of data or media guarantees.

[MA658](../MA658/PLAN.md) uses a private physical receipt reference to price the write/eviction/transfer cost of enforcing the intended limit before selecting a design. No policy switched.
