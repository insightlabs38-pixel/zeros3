# MA920: bounded verified-member assembly hint reduces cold allocation after MA919
3,584 exact signed responses, 32 cells, seven interleaved pairs. Both arms use the same MA919 private parser capacities and prior lazy suffix so this measures only the variable-size assembled recipe buffer. Cold means parsed CAR recipe bypass, not physical disk. Hint uses verified member descriptor lengths between 128 KiB and 8 MiB; actual member reading and original bounds checks still run.

- Wide synthetic CAR, cold early/late body: allocated byte ratios .729/.732 and CPU .920/.786. Cold index .839 allocated and .911 CPU.
- Independent curl release-byte CAR (9,281 sections), cold early/late: .865/.872 allocated and .842/.962 CPU. Cold index used .912 allocation, CPU 1.048 with unchanged observed rebuild count. Allocation *calls* nearly unchanged; real gain is fewer growth bytes.
- Warm/narrow lanes did not use a hint. Some measured controls vary despite unchanged route and work. Preserve exact experimental code and gate; neither a broad throughput claim nor a reason to enable a new default without a clean native holdout. Current MA919 patch and earlier index routines are independent.
