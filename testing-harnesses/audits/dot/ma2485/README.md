# MA2485: hold out real history and paged snapshot aliases

MA2481 proved large ordinary-object savings. Test the same optional roster change separately on a native store retaining thousands of past object versions and three actual paged snapshots, so many roots reference the same manifest UUID. Keep empty, short and multichunk honest controls. Require full exact reports and unchanged current/historical/snapshot findings while tracking the actual retained-versus-required roster. This checks release after the last enumerated root, not a mutation or storage-format change.

## Result
All 12 native reports matched, including 24,600 snapshot roots and 2,050 historical roots over 10,250 distinct live manifests. The candidate retained exactly ten (all multichunk) instead of all 10,250 verdicts. Whole allocated bytes were 109.94 MB median versus stock A/A medians near 122.05 and 132.64 MB. Local wall median fell, but one candidate run took 579 ms, so treat this as exact root/alias coverage and strong allocation evidence, not a tail-latency claim.
