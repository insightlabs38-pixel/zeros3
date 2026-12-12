# MA2080: normal signed reads below the adjusted memory bound
MA2078 controls the local retention budget under pressure. This
same-binary test compares old vs measured charging on the ordinary
cold signed release fixture after reopening for each arm. Each family
has five alternating pairs, nine exact signed whole/range reads per
arm (270 total). Both arms have the new map entry type, so this
isolates capacity charging, not the map layout.

Admissions are unchanged: curl 8, nginx 7, zstd 13 per arm.
Median allocated-byte ratios 0.997, 0.994, 0.998. Wall ratios 1.044,
1.010, 1.111; individual timing is highly mixed (e.g. curl 0.88–1.35),
and the sample does not establish a latency benefit or prove a
general timing regression. Only memory accounting is promoted in
the audit patch. Wider repeated reads are a separate tradeoff.
