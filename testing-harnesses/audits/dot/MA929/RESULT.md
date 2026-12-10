# MA929: whole CAR patch stack holds up on independent signed traffic
Pristine DF64 and exact already-qualified MA925 source, separate Linux amd64 Go 1.27 test binaries and seven alternating process pairs. 3,808 measured native signed local ranges with identical full fixture digests, response bytes, headers, and native dispatch. Fresh includes replacement of the complete representation read cache before each measured request; OS file pages are not flushed, so these are not disk-cold numbers. Curl 8.10.1 source bytes in a generated 12,793-section CAR and independent 8,371-section generated shape.

| Workload | CPU ratio | Wall ratio | Allocated bytes ratio | CPU wins / 7 |
|----|----:|----:|----:|----:|
| Wide release, fresh body | .156 | .135 | .365 | 7 |
| Wide generated, fresh body | .139 | .121 | .367 | 6 |
| Wide release, warm mixed | .462 | .435 | .652 | 7 |
| Wide generated, warm mixed | .495 | .449 | .732 | 7 |
| CARv1 warm control | .961 | .951 | 1.016 | 4 |
| No-index v2 warm control | .830 | .827 | .957 | 4 |

The two wide fresh body lanes allocated approximately 10.8/16.1 MB per request before and 3.90/5.86 MB after. Warm mixed lanes include short body and index reads; the paired improvement is stack evidence, not summed isolated ratios. Controls give no robust general throughput result, and CARv1's allocated bytes were modestly higher. No network, disk-cold, broader simultaneous workload or format claim. Code remains confined to audit/dot.
