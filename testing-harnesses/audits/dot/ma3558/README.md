# MA3558: bounded multipart paging on DF104/105
This is a current-owner clean requalification of the useful
selectors in MA3211, not a new result about the older baseline.
The archived source inputs are individually SHA-256 checked.
The part selector preserves old handling of historical numbers
outside today's valid part domain. The upload selector filters
the same compound cursor before collecting and typed sorting.
No new persistence, cache, or response schema.

Fifteen ordinary and fourteen runtime race groups, both Linux
builds, exact forward/inverse and current producer. Exact direct
oracles plus signed page traversal, overwrite and reopen,
multichar group markers, and complete/abort exclusions passed.
Four independent pairs of twelve direct method calls:
dense parts 32 median 8.12 ms to 17.8 us per 12 calls; late
parts 3.16 ms to 224 us. Wide upload late page 337 to 53 ms
per 12 calls and 35.8 to 3.37 MB allocated. Wide first page
retains the same approximate allocation; time lower in three
of four pairs. These are method costs, not signed throughput.
