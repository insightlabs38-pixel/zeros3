# Nominal row-slice geometry before native checks

The pinned Go 1.27 growth formula and an 88-byte 64-bit row give a model of allocation requests only. This excludes actual size-class rounding, page/string allocations, and the rest of signed response processing. It is not a latency or retained-heap measurement.

At 24,000 valid rows the model requests 11.38 MB of transient row-slice allocations incrementally, versus 2.38 MB after one bounded reservation. At 64 and 4,095 rows, the proposed guard is inert. A declared 24,000 rows with only 1,025 visited before a late failure adds about 2.11 MB without helping; the 32,768 cap limits even that increment to about 2.88 MB in this model. A 4-million-row declaration does not reserve. Counts don't authenticate data, and none of the existing walk, count or portable-frame checks are skipped.

The native decision gate must measure both complete replies and unchanged refusal; a later reservation is an explicit follow-up if failures or constrained heaps erase the benefit.
