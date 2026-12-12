# MA1729 | Scoped immutable reconstruction record hints

Test an implementation that reuses already loaded authority records only when explicitly selected by the exclusive offline repack entry. It resolves hints separately from speculative record overlays, so it does not disable the incumbent failed-body reload path. Online maintenance and other callers retain the previous estimator path. No body cache or validation result is shared across probes.

Five interleaved pairs per cohort, with exact complete reconstruction plans and replayed object bytes (20 paired observations overall):

| Fixture | Allocated bytes, fresh → hinted | Complete plan time |
|---|---:|---:|
| B5 blocked, 64 probes | 6,462,984 → 5,855,712 | 10.05 → 8.33 ms |
| Release blocked, 146 probes | 15,005,816 → 13,037,248 | 21.55 → 18.06 ms |

These numbers are for the complete estimator, not repack wall time or serving. Before selecting a standalone patch, keep existing reader field offsets, avoid a map lookup for readers without hints, and confirm the serving context allocation bucket is unchanged. Test wiring, race and architecture qualification separately.
