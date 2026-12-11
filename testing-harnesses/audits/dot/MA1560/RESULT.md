# MA1560: combined remote read, cache and prefetch patch

**Preferred read-side bundle** if taking the six changes together.
Apply `remote-read-cache-prefetch-df7172.patch` to DF71/72
`7f46a23d99a45afe261c205eeb7067023cfeaf32`, engine blob
`6eacd949501922ae8a80a1a84cfdabaf6434440a`, with zero fuzz.
This combines request assembly (MA1545), small page acquisition
(MA1550), exact span planning (MA1552), whole bundle prefetch
(MA1557), inline single fill (MA1558) and disk-write scratch
(MA1559). Does not include MA1540, the cold-offload bundle.

Verified content, signing and owner boundaries unchanged. No
change to cache widths, budgets, decoded record formats, polling,
multipart thresholds, range scheduling or trust policy. Whole
bundle reads can coalesce original covered pages but do not
widen their page union; partial reads keep original grouping.

Normal/race passed eight/seven focused tests including 80 exact
actual signed responses each, real endpoint namespace refresh,
bundle reads at both normal and tight budgets, exact pending-page
sharing (8 readers / 1 GET), concurrent disk tails/fallback width,
disk restart, and raw/blocked coverage through ordinary reads.
Both Linux builds and normal source seal passed.

Measured component allocation and request-count benefits are in
their individual reports. Do not add the savings across paths,
nor infer them as a global WAN speedup from the combined tests.
