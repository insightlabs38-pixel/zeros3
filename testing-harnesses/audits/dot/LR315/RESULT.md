# LR315: native demand pages largely remove stripe savings

**Verdict: NEGATIVE_WITH_EVIDENCE in the demand-only scope.** Captured all actual native persistent cache fills for 576 exact 4 KiB reads through local stores backed by real signed loopback offloading, two pinned release archive objects per family. The private measurement disabled speculative read-ahead and used 48 deterministic scatter or clustered ranges per object. Offloads read back exactly before publishing. 565 distinct pages were captured; each layout replayed the actual page offsets and width and verified all bytes/markers after reopening. Inline replay matched native payload block allocation exactly; three scratch filesets included an extra metadata extent (4–8 KiB), reported as physical bytes.

| Family | Native scattered pages | Stripe-256 physical savings, scatter | Stripe-256 savings, cluster |
|---|---:|---:|---:|
| curl | 182 | 5.90% | 0% |
| nginx | 142 | 0.87% | 0% |
| jq | 152 | 1.92% | 0% |

The real packed pages are more adjacent than the highly sparse synthetic stripes in LR314. Extra logical holes are not counted as physical costs, but the stripe still doubles explicit I/O calls. No tested case passed the physical threshold. No cache format or runtime code selected; LR316 checks the default read-ahead path rather than extrapolating from the demand-only artifact.
