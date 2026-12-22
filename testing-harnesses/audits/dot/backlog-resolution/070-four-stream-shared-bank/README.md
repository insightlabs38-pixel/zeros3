# DF135-I2: four-stream shared-table full-block follow-up

Independent follow-up of 066; identical exact versioned codec laboratory, bank serialization/parse and full block reconstruction, with a four-way shared-table stream for large columns (existing native scStreams rather than a serial full column). A valid four-stream candidate is selected when its actual column payload remains cheaper than incumbent, charging all four lengths, discriminator, and complete bank cost against held-out rows. Small columns retain the one-stream exact variant. Every selected full block reconstructs original bytes and page digests, with four rotated three-arm full decode trials. No native storage format patch.

Four existing authentic structured groups show that removing repeated code-table setup and parallelizing large-column decoding improves a meaningful part of the earlier slower full-block result, with modest padding/length cost; results differ by family. Extra confirmation on two independently fetched, predeclared source families:

| Fresh family | Class | Native payload | Existing static | Four-way shared incl bank | Median full native/static/shared ms |
|---|---|---:|---:|---:|---:|
| CLDR numbers | pages | 520,112 | 489,635 | 484,923 | 9.001 / 11.464 / 9.341 |
| | programs | 669,434 | 658,191 | 608,898 | 4.244 / 5.767 / 4.422 |
| Gateway CRDs | pages | 62,529 | 60,925 | 60,544 | 0.668 / 0.776 / 0.657 |
| | programs | 77,814 | 76,982 | 73,134 | 0.390 / 0.476 / 0.260 |

Fresh relative-program reduction ~9.0% / 6.0% including bank. Shared full decode nearly matches native on larger CLDR and improves Gateway. Original locale/CRD cohorts retain size benefit and relative full decode improves vs native on cert-manager, FormatJS and Prometheus, while CLDR dates remains slower; see actual per-arm raw logs. Exact code, source hashes and complete original/confirmation receipts preserved. This is sufficient reason to pursue a native bank feature with measured use selection, not to claim every codec use wins: actual shared-bank pack placement, index/repair/retention, proof lifetime and end-to-end native read are still separate. No format/default change in this unit.
